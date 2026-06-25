package routes

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/gofiber/fiber/v2"
	"zendx.io/P2P-Drive/models"
)

// Status returns the number of peers connected to the local IPFS node.
func Status(c *fiber.Ctx) error {
	req, err := http.NewRequest(http.MethodPost, ipfsAPIURL()+"/api/v0/swarm/peers", nil)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(models.Error{Error: err.Error()})
	}

	client := &http.Client{Timeout: 30 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: fmt.Sprintf("IPFS swarm/peers request failed: %v", err)})
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: "could not read IPFS response"})
	}
	if res.StatusCode < 200 || res.StatusCode >= 300 {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: fmt.Sprintf("IPFS returned %s: %s", res.Status, string(body))})
	}

	var peers models.SwarmPeersResponse
	if err := json.Unmarshal(body, &peers); err != nil {
		return c.Status(fiber.StatusBadGateway).JSON(models.Error{Error: "could not parse IPFS peers response"})
	}

	return c.JSON(fiber.Map{"peers": len(peers.Peers)})
}
