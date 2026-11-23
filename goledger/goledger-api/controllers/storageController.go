package controllers

import (
	"context"
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"goledger/commons"
	"goledger/goledger-api/messages"
	"goledger/goledger-core/services"
	"goledger/utils"
	"gorm.io/gorm"
	"net/http"
)

type MinioConfig struct {
	Endpoint        string
	AccessKeyID     string
	SecretAccessKey string
	UseSSl          bool
}

type StorageController struct {
	imageService *services.ImageService
	MinioConfig  *MinioConfig
}

func (sc *StorageController) Initialize(router *echo.Group, db *gorm.DB) {
	sc.imageService = services.NewImageService(db)
	sc.MinioConfig = &MinioConfig{
		Endpoint:        "storage.darikcloud.ir",
		AccessKeyID:     "darikcloud",
		SecretAccessKey: "dariksecret",
		UseSSl:          true,
	}

	router.POST("", sc.upload)
	router.GET("", sc.download)
	router.DELETE("", sc.delete)
}

func (sc *StorageController) delete(c echo.Context) error {

	return nil
}

func (sc *StorageController) download(c echo.Context) error {

	return nil
}

func (sc *StorageController) upload(c echo.Context) error {
	//-----------
	// Read file
	//-----------

	// Source
	file, err := c.FormFile("file")
	if err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: err.Error(),
		})
	}
	src, err := file.Open()
	if err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: err.Error(),
		})
	}
	defer src.Close()

	ctx := context.Background()

	// Initialize minio client object.
	minioClient, err := minio.New(sc.MinioConfig.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(sc.MinioConfig.AccessKeyID, sc.MinioConfig.SecretAccessKey, ""),
		Secure: sc.MinioConfig.UseSSl,
	})
	if err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: err.Error(),
		})
	}

	// Make a new bucket called mymusic.
	bucketName := "images"

	err = minioClient.MakeBucket(ctx, bucketName, minio.MakeBucketOptions{})
	if err != nil {
		// Check to see if we already own this bucket (which happens if you run this twice)
		exists, errBucketExists := minioClient.BucketExists(ctx, bucketName)
		if errBucketExists == nil && exists {
			utils.Log("info", fmt.Sprintf("We already own %s\n", bucketName))
		} else {
			utils.Log("error", err.Error())
			return c.JSON(http.StatusInternalServerError, &commons.ApiResponse{
				Data:    nil,
				Message: err.Error(),
			})
		}
	}

	contentType := file.Header.Get("Content-Type")

	// Upload the zip file with PutObject
	n, err := minioClient.PutObject(ctx, bucketName, file.Filename, src, file.Size, minio.PutObjectOptions{ContentType: contentType})
	if err != nil {
		utils.Log("error", err.Error())
		return c.JSON(http.StatusInternalServerError, &commons.ApiResponse{
			Data:    nil,
			Message: err.Error(),
		})
	}

	return c.JSON(http.StatusOK, &commons.ApiResponse{
		Data:    n,
		Message: messages.SuccessCreated,
	})
}
