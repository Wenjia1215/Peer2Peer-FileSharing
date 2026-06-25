package routes

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/gofiber/fiber/v2"
	"zendx.io/P2P-Drive/models"
)

// Get returns raw IPFS block data for the supplied content hash.
func Get(c *fiber.Ctx) error {
	arg := c.Query("arg")
	if arg == "" {
		return c.Status(fiber.StatusBadRequest).JSON(models.Error{Error: "arg query parameter is required"})
	}

	endpoint := ipfsAPIURL() + "/api/v0/block/get?arg=" + url.QueryEscape(arg)
	req, err := http.NewRequest(http.MethodPost, endpoint, nil)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}

	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: fmt.Sprintf("IPFS block/get request failed: %v", err)})
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: "could not read IPFS response"})
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: fmt.Sprintf("IPFS returned %s: %s", res.Status, string(body))})
	}

	c.Set(fiber.HeaderContentType, fiber.MIMEOctetStream)
	return c.Send(body)
}
