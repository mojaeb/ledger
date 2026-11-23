package helpers

import (
	"fmt"
	"goledger/commons"
	"goledger/config"
	"goledger/goledger-core/schemaHelper"
	"goledger/utils"
	"gorm.io/gorm"
	"reflect"
	"strings"
	"time"
)

func ParseFiltering(query *gorm.DB, filters *[]commons.Filtering, useOrCondition bool) *gorm.DB {

	if filters == nil {
		return query
	}
	orConditionQueryStr := ""
	var prevFilter commons.Filtering
	var prevCondition *string
	for _, filter := range *filters {
		var condition string
		var orCondition string

		if strings.Contains(filter.FieldName, "datetime") ||
			strings.Contains(filter.FieldName, "date_time") ||
			strings.Contains(filter.FieldName, "created_at") ||
			strings.Contains(filter.FieldName, "updated_at") ||
			strings.Contains(filter.FieldName, "deleted_at") ||
			strings.Contains(filter.FieldName, "modified") ||
			strings.Contains(filter.FieldName, "cheque_due_date") {
			filter.FieldName = fmt.Sprintf("%s::date", filter.FieldName)
		}

		if strings.Contains(filter.FieldName, "datetime") && reflect.TypeOf(filter.Value).Kind() != reflect.Slice {
			filter.FieldName = fmt.Sprintf("%s::date", filter.FieldName)

			date, err := time.Parse(config.DateTimeFormat, fmt.Sprintf("%s", filter.Value))
			if err == nil {
				filter.Value = date.Format(config.GregorianDateTimeFormat)
			}
		}

		if strings.HasPrefix(filter.FieldName, "meta.") || strings.HasPrefix(filter.FieldName, "meta_properties.") {
			split := strings.Split(filter.FieldName, ".")
			if len(split) > 1 {
				//	filter.FieldName = fmt.Sprintf(" json_extract_path_text(")
				for i, str := range split {

					if i == 0 {
						//	filter.FieldName += fmt.Sprintf("\"%s\"::json", str)
						filter.FieldName = fmt.Sprintf("(%s", str)
						continue
					}

					if i == len(split)-1 {
						//	filter.FieldName += fmt.Sprintf(", '%s') ", str)
						valueType := "TEXT"
						valueKind := reflect.TypeOf(filter.Value).Kind()

						switch valueKind {
						case reflect.Float64:
							valueType = "FLOAT"
							break
						case reflect.Float32:
							valueType = "FLOAT"
							break
						case reflect.Int32:
							valueType = "FLOAT"
							break
						case reflect.Int64:
							valueType = "FLOAT"
							break
						case reflect.Bool:
							valueType = "BOOL"
							break
						default:
							valueType = "TEXT"
							break
						}
						filter.FieldName += fmt.Sprintf(" ->> '%s')::%s ", str, valueType)

					} else {

						filter.FieldName += fmt.Sprintf(" -> '%s'", str)
					}

				}
			}
		}

		switch filter.Operator {
		case "eq":

			condition = fmt.Sprintf("%s = ?", filter.FieldName)
			orCondition = fmt.Sprintf("%s = %s", filter.FieldName, filter.Value)

			break
		case "ne":

			condition = fmt.Sprintf("%s <> ?", filter.FieldName)
			orCondition = fmt.Sprintf("%s <> %s", filter.FieldName, filter.Value)

			break
		case "gt":

			condition = fmt.Sprintf("%s > ?", filter.FieldName)
			orCondition = fmt.Sprintf("%s > %s", filter.FieldName, filter.Value)

			break
		case "lt":

			condition = fmt.Sprintf("%s < ?", filter.FieldName)
			orCondition = fmt.Sprintf("%s < %s", filter.FieldName, filter.Value)

			break
		case "ge":

			condition = fmt.Sprintf("%s >= ?", filter.FieldName)
			orCondition = fmt.Sprintf("%s >= %s", filter.FieldName, filter.Value)

			break
		case "le":

			condition = fmt.Sprintf("%s <= ?", filter.FieldName)
			orCondition = fmt.Sprintf("%s <= %s", filter.FieldName, filter.Value)

			break
		case "bt":

			condition = fmt.Sprintf("%s BETWEEN ? AND ?", filter.FieldName)
			value := filter.Value.([]interface{})

			if strings.Contains(filter.FieldName, "datetime") ||
				strings.Contains(filter.FieldName, "date_time") ||
				strings.Contains(filter.FieldName, "created_at") ||
				strings.Contains(filter.FieldName, "updated_at") ||
				strings.Contains(filter.FieldName, "deleted_at") ||
				strings.Contains(filter.FieldName, "modified") ||
				strings.Contains(filter.FieldName, "cheque_due_date") {

				filter.FieldName = fmt.Sprintf("%s::date", filter.FieldName)
				date1, errDate1 := time.Parse(config.DateTimeFormat, fmt.Sprintf("%s", value[0]))
				date2, errDate2 := time.Parse(config.DateTimeFormat, fmt.Sprintf("%s", value[1]))
				if errDate1 == nil {
					value[0] = date1.Format(config.GregorianDateTimeFormat)
				}
				if errDate2 == nil {
					value[1] = date2.Format(config.GregorianDateTimeFormat)
				}
			}

			orCondition = fmt.Sprintf("%s >= %s AND %s <= %s", filter.FieldName, value[0], filter.FieldName, value[1])

			break
		case "cn":

			orCondition = fmt.Sprintf("%s like %s%s%s", filter.FieldName, "'%", filter.Value, "%'")
			if useOrCondition == false {
				value := fmt.Sprintf("%s%s%s", "%", filter.Value, "%")
				query = query.Where(fmt.Sprintf("%s like ?", filter.FieldName), value)
			}

			break
		default:
			break
		}

		orConditionQueryStr += fmt.Sprintf("OR %s ", orCondition)
		if condition != "" {

			if reflect.TypeOf(filter.Value).Kind() == reflect.Slice {
				if useOrCondition == false {
					query = query.Where(condition, filter.Value.([]interface{})...)
				}
			} else {
				if useOrCondition == true {
					if prevCondition != nil && prevFilter.Value != "" {

						switch filter.Operator {
						case "eq":
							condition = fmt.Sprintf("(%s or %s = ?)", *prevCondition, filter.FieldName)
							break
						case "ne":
							condition = fmt.Sprintf("(%s or %s <> ?)", *prevCondition, filter.FieldName)
							break
						case "gt":
							condition = fmt.Sprintf("(%s or %s > ?)", *prevCondition, filter.FieldName)
							break
						case "lt":
							condition = fmt.Sprintf("(%s or %s < ?)", *prevCondition, filter.FieldName)
							break
						case "ge":
							condition = fmt.Sprintf("(%s or %s >= ?)", *prevCondition, filter.FieldName)
							break
						case "le":
							condition = fmt.Sprintf("(%s or %s <= ?)", *prevCondition, filter.FieldName)
							break
						case "bt":
							condition = fmt.Sprintf("(%s or (%s BETWEEN ? AND ?))", *prevCondition, filter.FieldName)
							break
						case "cn":
							value := fmt.Sprintf("%s%s%s", "%", filter.Value, "%")
							query = query.Where(fmt.Sprintf("%s like ?", filter.FieldName), value)
							break
						default:
							break
						}

					}

				} else {
					query = query.Where(condition, filter.Value)
				}

			}

		}
		prevFilter = filter
		prevCondition = &condition

	}
	if strings.HasPrefix(orConditionQueryStr, "OR") {
		orConditionQueryStr = strings.Trim(orConditionQueryStr, orConditionQueryStr[0:2])
	}

	if useOrCondition {
		query = query.Where(orConditionQueryStr)
	}

	return query

}

func ParseOrdering(query *gorm.DB, orderBy *commons.Ordering) *gorm.DB {
	if orderBy == nil || orderBy.FieldName == "" {
		return query
	}
	query = query.Order(orderBy.FieldName + " " + orderBy.Sort)
	return query
}

func ParsePreLoads(query *gorm.DB, preLoads *[]string, preloadConditions *commons.PreloadConditions) *gorm.DB {
	if preLoads == nil {
		return query
	}
	//	conditions := *preloadConditions
	for _, preload := range *preLoads {
		//if conditions !=nil && conditions[preload].Value != nil  {
		//	query = query.Preload( preload,fmt.Sprintf("%s=?",conditions[preload].Key), conditions[preload].Value)
		//}else {
		//	query = query.Preload(preload)
		//}

		query = query.Preload(preload)
	}
	return query
}

func ParseSelects(query *gorm.DB, selects []string) *gorm.DB {
	if selects == nil || len(selects) == 0 {
		return query
	}
	query = query.Select(selects)
	return query
}

func FindAllGeneric(params *FindAllParams) commons.ResultSet {
	resultSet := commons.ResultSet{}
	//	db := params.Db //, _ := database.GetConnectionForSchema(utils.GetSchema(int64(params.TenantId)))
	tx := params.Db
	if params.IgnoreTransaction == false {
		tx = schemaHelper.Start(params.Db, int64(params.TenantId))
	}
	//tx.Exec(fmt.Sprintf("SET search_path to tenant_%d", params.TenantId))
	tx = tx.Model(params.Model)

	var p = commons.Pagination{}
	var total int64
	// CREATE a slice to begin with
	myType := reflect.TypeOf(params.Model)
	slice := reflect.MakeSlice(reflect.SliceOf(myType), 0, int(total))
	tx = ParseFiltering(tx, params.Filters, params.UseOrCondition)
	tx = ParsePreLoads(tx, params.PreLoads, params.PreloadConditions)

	tx.Count(&total)
	tx = ParseOrdering(tx, params.OrderBy)
	var pagination = p.Paginate(uint(total), params.PerPage, params.Page)

	if params.IgnorePagination == false {
		tx = tx.Offset(int(pagination.GetOffset())).Limit(int(pagination.PerPage))
	}
	x := reflect.New(slice.Type())
	x.Elem().Set(slice)
	if params.Selects != nil {
		tx = ParseSelects(tx, *params.Selects)
	}

	err := tx.Find(x.Interface()).Error
	if err != nil {
		utils.Log("error", err.Error())
		schemaHelper.Rollback(tx)

	} else {

		schemaHelper.Commit(tx)
	}

	resultSet.Data = x.Interface()
	resultSet.Pagination = pagination
	resultSet.OrderBy = params.OrderBy
	resultSet.Filters = params.Filters
	return resultSet
}

type FindAllParams struct {
	Model             interface{}
	Schema            string
	TenantId          int
	Db                *gorm.DB
	Page              uint
	PerPage           uint
	OrderBy           *commons.Ordering
	Filters           *[]commons.Filtering
	UseOrCondition    bool
	IgnorePagination  bool
	PreLoads          *[]string
	PreloadConditions *commons.PreloadConditions
	IgnoreTransaction bool
	Selects           *[]string
}
