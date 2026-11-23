package controllers

import (
	"fmt"
	"github.com/casbin/casbin/v2"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/globals"
	"goledger/goledger-api/localization"
	"goledger/goledger-core/dtos"
	"goledger/goledger-core/error_messages"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
	"strings"
)

type PoliciesController struct {
	enforcer     *casbin.CachedEnforcer
	localization *localization.Localization
	Db           *gorm.DB
}

/*
* Initialize the Controller
* It will create new instance of PoliciesController
 */
func (p *PoliciesController) Initialize(router *echo.Group, db *gorm.DB) {
	p.enforcer = globals.CasbinEnforcer
	p.localization = localization.NewLocalization()
	p.Db = db

	//router.POST("", p.addPolicies, middlewares.TenantMiddleWare(p.Db), middlewares.MemberMiddleware(p.Db), middlewares.PolicyMiddleware)
	router.GET("", p.getPolicies)
	router.GET("/role/:role", p.getRolePolicies)
	router.PUT("/role/:role", p.replacePolicies)
	//router.PUT("/remove", p.removePolicies, middlewares.TenantMiddleWare(p.Db), middlewares.MemberMiddleware(p.Db), middlewares.PolicyMiddleware)

}

func (p *PoliciesController) replacePolicies(c echo.Context) error {

	var model dtos.ReplacePolicyDto
	var newPolicies [][]string
	tenantId := fmt.Sprintf("%d", c.Get("tenantId"))
	//tenantId := "1"
	err := c.Bind(&model)
	if err != nil {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      p.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	model.Role = c.Param("role")
	currentRole := c.Get("role").(string)
	if model.Role == currentRole {
		return c.JSON(
			http.StatusNotAcceptable,
			commons.ApiResponse{
				Message:      p.localization.LoadMessage(c, error_messages.SelfRoleChangeNotAllowed),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	policies := p.enforcer.GetFilteredPolicy(0, model.Role, tenantId)
	fmt.Printf("%+v\n", policies)
	isSuperAdmin := false
	if policies != nil && len(policies) > 0 {
		for _, p := range policies {
			if p[2] == "/*" || p[2] == "/v1*" || p[2] == "/v1/*" {
				isSuperAdmin = true
				break
			}
		}
	}

	if isSuperAdmin == true {
		return c.JSON(
			http.StatusNotAcceptable,
			commons.ApiResponse{
				Message:      p.localization.LoadMessage(c, error_messages.SuperAdminChangeNotAllowed),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
				Data:         nil,
			})
	} else {
		/*		for _, defaultPermission := range commons.TrustedPermissions {
				policy := make([]string, 4)
				policy[0] = strings.ToLower(model.Role)
				policy[1] = tenantId
				policy[2] = defaultPermission[0]
				policy[3] = defaultPermission[1]
				newPolicies = append(newPolicies, policy)
			}*/

		if len(model.Policies) > 0 {
			//newPolicies = make([][]string,len(model.Policies))
			for _, row := range model.Policies {
				policy := make([]string, 4)
				policy[0] = strings.ToLower(model.Role)
				policy[1] = tenantId
				policy[2] = strings.ToLower(row.Object)
				policy[3] = strings.ToLower(row.Action)
				newPolicies = append(newPolicies, policy)
			}
		}

		utils.Log("debug", "removing policies....")
		_, err = p.enforcer.RemovePolicies(policies)
		if err != nil {
			return c.JSON(
				http.StatusInternalServerError,
				commons.ApiResponse{
					Message:      p.localization.LoadMessage(c, err.Error()),
					ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
					Data:         nil,
				})
		}

		p.enforcer.InvalidateCache()
		utils.Log("debug", "Adding new  policies....")
		_, err = p.enforcer.AddPolicies(newPolicies)
		if err != nil {
			return c.JSON(
				http.StatusInternalServerError,
				commons.ApiResponse{
					Message:      p.localization.LoadMessage(c, err.Error()),
					ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
					Data:         nil,
				})
		}

		p.enforcer.InvalidateCache()

		return c.JSON(
			http.StatusOK,
			commons.ApiResponse{
				Message:      p.localization.LoadMessage(c, localization.SuccessUpdated),
				ResponseCode: commons.RESP_CODE_OK,
				Data:         model,
			})
	}
}

func (p *PoliciesController) getRolePolicies(c echo.Context) error {

	tenantId := fmt.Sprintf("%d", c.Get("tenantId"))
	//tenantId := "2"
	role := c.Param("role")

	policies := p.enforcer.GetFilteredPolicy(0, role, tenantId)

	result := normalizePoliciesResult(policies, role, false)
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			ResponseCode: commons.RESP_CODE_OK,
			Data:         result,
		})
}

func normalizePoliciesResult(policies [][]string, roleName string, includeTrusted bool) dtos.ReplacePolicyDto {
	result := dtos.ReplacePolicyDto{
		Role: roleName,
	}
	for _, row := range policies {
		isTrusted := false
		for _, trust := range commons.TrustedPermissions {
			if trust[0] == row[2] && trust[1] == row[3] {
				isTrusted = true
				break
			}
		}
		policy := dtos.ReplacePolicyRecordDto{
			Object: row[2],
			Action: row[3],
		}
		if includeTrusted == true {
			result.Policies = append(result.Policies, policy)
		} else {
			if isTrusted == false {
				result.Policies = append(result.Policies, policy)
			}
		}

	}

	return result
}

func (p *PoliciesController) getPolicies(c echo.Context) error {
	user := c.Get("username").(string)
	role := c.Get("role").(string)
	tenantId := fmt.Sprintf("%d", c.Get("tenantId"))
	policiesArray, err := p.enforcer.GetImplicitPermissionsForUser(user, tenantId)
	if err != nil {
		return err
	}

	//var policies []*models.Policy
	//if policiesArray != nil {
	//	for _, p := range policiesArray {
	//		policies = append(policies, &models.Policy{Subject: p[0], Domain: p[1], Object: p[2], Action: p[3]})
	//	}
	//}

	result := normalizePoliciesResult(policiesArray, role, true)
	return c.JSON(
		http.StatusOK,
		commons.ApiResponse{
			ResponseCode: commons.RESP_CODE_OK,
			Data:         result,
		})
}

func (p *PoliciesController) addPolicies(c echo.Context) error {
	tenantId := fmt.Sprintf("%d", c.Get("tenantId"))
	var policies [][]string
	if err := c.Bind(&policies); err != nil {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      p.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	for _, rule := range policies {
		rule[1] = tenantId
	}
	_, err := p.enforcer.AddPolicies(policies)
	if err != nil {
		return err
	}
	//p.enforcer.SavePolicy()
	p.enforcer.InvalidateCache()
	//	_ = p.enforcer.LoadPolicy()
	return c.JSON(
		http.StatusCreated,
		commons.ApiResponse{
			Message:      p.localization.LoadMessage(c, localization.SuccessCreated),
			ResponseCode: commons.RESP_CODE_OK,
			Data:         policies,
		})

}

func (p *PoliciesController) removePolicies(c echo.Context) error {
	tenantId := fmt.Sprintf("%d", c.Get("tenantId"))
	var policies [][]string
	if err := c.Bind(&policies); err != nil {
		utils.Log("error", err)
		return c.JSON(
			http.StatusBadRequest,
			commons.ApiResponse{
				Message:      p.localization.LoadMessage(c, localization.BadRequest),
				ResponseCode: commons.RESP_CODE_UNKNOWN_ERROR,
			})
	}
	for _, rule := range policies {
		rule[1] = tenantId
	}
	_, err := p.enforcer.RemovePolicies(policies)
	if err != nil {
		return err
	}
	//	p.enforcer.SavePolicy()
	p.enforcer.InvalidateCache()
	//_ = p.enforcer.LoadPolicy()
	return c.JSON(
		http.StatusCreated,
		commons.ApiResponse{
			Message:      p.localization.LoadMessage(c, localization.SuccessCreated),
			ResponseCode: commons.RESP_CODE_OK,
			Data:         policies,
		})

}
