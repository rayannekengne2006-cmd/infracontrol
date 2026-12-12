package handlers

import (
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Machine struct {
	ID        int64     `json:"id"`
	Hostname  string    `json:"hostname"`
	OS        string    `json:"os"`
	Arch      string    `json:"arch"`
	MAC       string    `json:"mac"`
	IPv4      string    `json:"ipv4"`
	IPv6      string    `json:"ipv6"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type MachineRequest struct {
	Hostname string  `json:"hostname" binding:"required"`
	OS       *string `json:"os"`
	Arch     *string `json:"arch"`
	MAC      *string `json:"mac"`
	IPv4     *string `json:"ipv4"`
	IPv6     *string `json:"ipv6"`
}

func validateMachineRequest(request MachineRequest) string {
	if strings.TrimSpace(request.Hostname) == "" {
		return "Le nom d'hôte est obligatoire"
	}

	if request.MAC != nil && strings.TrimSpace(*request.MAC) != "" {
		if _, err := net.ParseMAC(strings.TrimSpace(*request.MAC)); err != nil {
			return "Adresse MAC invalide"
		}
	}

	if request.IPv4 != nil && strings.TrimSpace(*request.IPv4) != "" {
		ip := net.ParseIP(strings.TrimSpace(*request.IPv4))
		if ip == nil || ip.To4() == nil {
			return "Adresse IPv4 invalide"
		}
	}

	if request.IPv6 != nil && strings.TrimSpace(*request.IPv6) != "" {
		ip := net.ParseIP(strings.TrimSpace(*request.IPv6))
		if ip == nil || ip.To4() != nil {
			return "Adresse IPv6 invalide"
		}
	}

	return ""
}

func normalizeMachineRequest(request *MachineRequest) {
	if request.OS != nil {
		value := strings.TrimSpace(*request.OS)
		request.OS = &value
	}
	if request.Arch != nil {
		value := strings.TrimSpace(*request.Arch)
		request.Arch = &value
	}
	if request.MAC != nil {
		value := strings.TrimSpace(*request.MAC)
		if value == "" {
			request.MAC = nil
		} else {
			request.MAC = &value
		}
	}
	if request.IPv4 != nil {
		value := strings.TrimSpace(*request.IPv4)
		if value == "" {
			request.IPv4 = nil
		} else {
			request.IPv4 = &value
		}
	}
	if request.IPv6 != nil {
		value := strings.TrimSpace(*request.IPv6)
		if value == "" {
			request.IPv6 = nil
		} else {
			request.IPv6 = &value
		}
	}
}

func ListMachines(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
		if err != nil || limit < 1 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Limite invalide"})
			return
		}
		if limit > 100 {
			limit = 100
		}

		offset, err := strconv.Atoi(c.DefaultQuery("offset", "0"))
		if err != nil || offset < 0 {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Décalage invalide"})
			return
		}

		search := strings.TrimSpace(c.Query("search"))
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT id, hostname, COALESCE(os, ''),
			        COALESCE(arch, ''), COALESCE(mac, ''),
			        COALESCE(ipv4::text, ''), COALESCE(ipv6::text, ''),
			        created_at, updated_at
			 FROM machines
			 WHERE ($1 = '' OR hostname ILIKE '%' || $1 || '%' OR mac ILIKE '%' || $1 || '%')
			 ORDER BY hostname ASC
			 LIMIT $2 OFFSET $3`,
			search,
			limit,
			offset,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de charger les machines"})
			return
		}
		defer rows.Close()

		machines := make([]Machine, 0)
		for rows.Next() {
			var machine Machine
			if err := rows.Scan(
				&machine.ID,
				&machine.Hostname,
				&machine.OS,
				&machine.Arch,
				&machine.MAC,
				&machine.IPv4,
				&machine.IPv6,
				&machine.CreatedAt,
				&machine.UpdatedAt,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Erreur lors de la lecture des machines"})
				return
			}
			machines = append(machines, machine)
		}
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Erreur lors de la lecture des machines"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   machines,
			"limit":  limit,
			"offset": offset,
		})
	}
}

func CreateMachine(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var request MachineRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Données invalides"})
			return
		}
		request.Hostname = strings.TrimSpace(request.Hostname)
		normalizeMachineRequest(&request)
		if message := validateMachineRequest(request); message != "" {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": message})
			return
		}

		var machine Machine
		err := db.QueryRow(
			c.Request.Context(),
			`INSERT INTO machines (hostname, os, arch, mac, ipv4, ipv6)
			 VALUES ($1, $2, $3, $4, $5, $6)
			 RETURNING id, hostname, COALESCE(os, ''),
			           COALESCE(arch, ''), COALESCE(mac, ''),
			           COALESCE(ipv4::text, ''), COALESCE(ipv6::text, ''),
			           created_at, updated_at`,
			request.Hostname,
			request.OS,
			request.Arch,
			request.MAC,
			request.IPv4,
			request.IPv6,
		).Scan(
			&machine.ID,
			&machine.Hostname,
			&machine.OS,
			&machine.Arch,
			&machine.MAC,
			&machine.IPv4,
			&machine.IPv6,
			&machine.CreatedAt,
			&machine.UpdatedAt,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de créer la machine"})
			return
		}

		c.JSON(http.StatusCreated, gin.H{"status": "success", "data": machine})
	}
}

func GetMachine(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseMachineID(c)
		if !ok {
			return
		}

		var machine Machine
		err := db.QueryRow(
			c.Request.Context(),
			`SELECT id, hostname, COALESCE(os, ''),
			        COALESCE(arch, ''), COALESCE(mac, ''),
			        COALESCE(ipv4::text, ''), COALESCE(ipv6::text, ''),
			        created_at, updated_at
			 FROM machines
			 WHERE id = $1`,
			id,
		).Scan(
			&machine.ID,
			&machine.Hostname,
			&machine.OS,
			&machine.Arch,
			&machine.MAC,
			&machine.IPv4,
			&machine.IPv6,
			&machine.CreatedAt,
			&machine.UpdatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Machine introuvable"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de charger la machine"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "success", "data": machine})
	}
}

func UpdateMachine(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseMachineID(c)
		if !ok {
			return
		}

		var request MachineRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Données invalides"})
			return
		}
		request.Hostname = strings.TrimSpace(request.Hostname)
		normalizeMachineRequest(&request)
		if message := validateMachineRequest(request); message != "" {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": message})
			return
		}

		var machine Machine
		err := db.QueryRow(
			c.Request.Context(),
			`UPDATE machines
			 SET hostname = $1, os = $2, arch = $3, mac = $4,
			     ipv4 = $5, ipv6 = $6, updated_at = NOW()
			 WHERE id = $7
			 RETURNING id, hostname, COALESCE(os, ''),
			           COALESCE(arch, ''), COALESCE(mac, ''),
			           COALESCE(ipv4::text, ''), COALESCE(ipv6::text, ''),
			           created_at, updated_at`,
			request.Hostname,
			request.OS,
			request.Arch,
			request.MAC,
			request.IPv4,
			request.IPv6,
			id,
		).Scan(
			&machine.ID,
			&machine.Hostname,
			&machine.OS,
			&machine.Arch,
			&machine.MAC,
			&machine.IPv4,
			&machine.IPv6,
			&machine.CreatedAt,
			&machine.UpdatedAt,
		)
		if errors.Is(err, pgx.ErrNoRows) {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Machine introuvable"})
			return
		}
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de mettre à jour la machine"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "success", "data": machine})
	}
}

func DeleteMachine(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id, ok := parseMachineID(c)
		if !ok {
			return
		}

		result, err := db.Exec(
			c.Request.Context(),
			`DELETE FROM machines WHERE id = $1`,
			id,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de supprimer la machine"})
			return
		}
		if result.RowsAffected() == 0 {
			c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Machine introuvable"})
			return
		}

		c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Machine supprimée"})
	}
}

func parseMachineID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id < 1 {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Identifiant de machine invalide"})
		return 0, false
	}
	return id, true
}
