package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgxpool"
)

type BatteryMeasurement struct {
	MachineID int64     `json:"machine_id"`
	Hostname  string    `json:"hostname"`
	Percent   float64   `json:"percent"`
	RecordedAt time.Time `json:"recorded_at"`
}

func ListBatteryMeasurements(db *pgxpool.Pool) gin.HandlerFunc {
	return func(c *gin.Context) {
		rows, err := db.Query(
			c.Request.Context(),
			`SELECT DISTINCT ON (m.id)
			        m.id, m.hostname, metric.value, metric.timestamp
			 FROM machines AS m
			 JOIN agents AS a ON a.machine_id = m.id AND a.status = 'approved'
			 JOIN metrics AS metric ON metric.agent_id = a.id
			 WHERE metric.metric_type = 'battery'
			 ORDER BY m.id, metric.timestamp DESC`,
		)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Impossible de charger les mesures de batterie"})
			return
		}
		defer rows.Close()

		measurements := make([]BatteryMeasurement, 0)
		for rows.Next() {
			var measurement BatteryMeasurement
			if err := rows.Scan(
				&measurement.MachineID,
				&measurement.Hostname,
				&measurement.Percent,
				&measurement.RecordedAt,
			); err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Erreur lors de la lecture des mesures de batterie"})
				return
			}
			measurements = append(measurements, measurement)
		}
		if err := rows.Err(); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Erreur lors de la lecture des mesures de batterie"})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"status": "success",
			"data":   measurements,
		})
	}
}
