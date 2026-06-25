package routes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"zendx.io/P2P-Drive/models"
)

const defaultIPFSAPIURL = "http://127.0.0.1:5001"
const defaultIPFSGatewayURL = "https://ipfs.io/ipfs"

func ipfsAPIURL() string {
	value := strings.TrimRight(os.Getenv("IPFS_API_URL"), "/")
	if value == "" {
		return defaultIPFSAPIURL
	}
	return value
}

func ipfsGatewayURL() string {
	value := strings.TrimRight(os.Getenv("IPFS_GATEWAY_URL"), "/")
	if value == "" {
		return defaultIPFSGatewayURL
	}
	return value
}

// Add uploads a multipart file to the local IPFS daemon and stores metadata in MongoDB.
func Add(c *fiber.Ctx) error {
	owner := c.Query("Token")
	if owner == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "Token query parameter is required"})
	}

	fileHeader, err := c.FormFile("File")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "multipart form field 'File' is required"})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "could not open uploaded file"})
	}
	defer file.Close()

	payload := &bytes.Buffer{}
	writer := multipart.NewWriter(payload)
	formFile, err := writer.CreateFormFile("file", fileHeader.Filename)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: "could not create IPFS multipart payload"})
	}

	if _, err := io.Copy(formFile, file); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: "could not copy uploaded file"})
	}
	if err := writer.Close(); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: "could not finalize IPFS multipart payload"})
	}

	req, err := http.NewRequest(http.MethodPost, ipfsAPIURL()+"/api/v0/add", payload)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())

	client := &http.Client{Timeout: 60 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: fmt.Sprintf("IPFS add request failed: %v", err)})
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: "could not read IPFS response"})
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: fmt.Sprintf("IPFS returned %s: %s", res.Status, string(body))})
	}

	var response models.AddResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: "could not parse IPFS add response"})
	}
	if response.Hash == "" {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: "IPFS response did not include a hash"})
	}

	response.Link = ipfsGatewayURL() + "/" + response.Hash + "/"
	response.Owner = owner

	database, err := Connection()
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}
	defer database.CloseClientDB()

	if err := database.DBupload(response); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}

	return c.JSON(response)
}
