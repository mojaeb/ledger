package middlewares

import (
	"fmt"
	"github.com/labstack/echo/v4"
	"goledger/commons"
	"goledger/goledger-api/localization"
	"goledger/goledger-core/error_messages"
	"goledger/utils"
	"net/http"
	"path/filepath"
	"strings"
)

func ExcelUploadMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(context echo.Context) error {

		multipartFiles, err := context.MultipartForm()

		if err != nil {
			return echo.NewHTTPError(http.StatusBadRequest, commons.ApiResponse{
				Message: err.Error(),
			})
		}

		var filesSize int64 = 0
		translator := localization.NewLocalization()
		requestContainsFile := false
		hasWrongExtension := true
		allowedMaxSize := utils.GetEnvProperty("EXCEL_ALLOWED_MAX_SIZE", nil)
		allowedExtension := utils.GetEnvProperty("EXCEL_ALLOWED_EXTENSIONS", nil)
		maxSize, err := utils.ConvertStringToInt(allowedMaxSize)

		if err != nil {

			return echo.NewHTTPError(http.StatusInternalServerError, commons.ApiResponse{
				Message: err.Error(),
			})
		}

		if multipartFiles != nil {

			for _, fileHeaders := range multipartFiles.File {

				if fileHeaders != nil {

					for _, file := range fileHeaders {

						if file != nil {
							requestContainsFile = true
							fileExtension := filepath.Ext(file.Filename)
							if strings.Contains(fileExtension, ".") {
								fileExtension = strings.Trim(fileExtension, ".")
							}
							filesSize += file.Size
							if allowedExtension != "*" {
								extensions := strings.Split(allowedExtension, ",")

								for _, ext := range extensions {
									if strings.TrimSpace(fileExtension) == strings.TrimSpace(ext) {
										hasWrongExtension = false
									}
								}
							} else {

								hasWrongExtension = false
							}
						}
					}
				}
			}

			if hasWrongExtension && requestContainsFile {

				return echo.NewHTTPError(http.StatusBadRequest, commons.ApiResponse{
					Message:      translator.LoadMessage(context, error_messages.ExcelExtensionError),
					ResponseCode: http.StatusBadRequest,
				})
			}

			if filesSize > 0 && requestContainsFile && ((filesSize/1024)/1024) > maxSize {

				message := fmt.Sprintf(translator.LoadMessage(context, error_messages.ExcelMaxSizeError), allowedMaxSize)
				return echo.NewHTTPError(http.StatusBadRequest, commons.ApiResponse{
					Message: translator.LoadMessage(context, message),
				})
			}
		}

		return next(context)
	}
}
