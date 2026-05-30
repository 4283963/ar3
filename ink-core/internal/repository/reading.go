package repository

import (
	"database/sql"
	"log"

	"ink-core/pkg/models"
)

type ReadingRepository struct {
	db *sql.DB
}

func NewReadingRepository(db *sql.DB) *ReadingRepository {
	return &ReadingRepository{db: db}
}

func (r *ReadingRepository) InsertReadings(nodeID string, readings []models.SensorReading) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	stmt, err := tx.Prepare(`
		INSERT INTO temperature_readings 
		(sensor_id, node_id, temperature, position_x, position_y, timestamp)
		VALUES (?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		tx.Rollback()
		return err
	}
	defer stmt.Close()

	for _, reading := range readings {
		_, err := stmt.Exec(
			reading.SensorID,
			nodeID,
			reading.Temperature,
			reading.PositionX,
			reading.PositionY,
			reading.Timestamp,
		)
		if err != nil {
			tx.Rollback()
			return err
		}
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("Inserted %d readings from node %s", len(readings), nodeID)
	return nil
}

func (r *ReadingRepository) GetLatestTemperatures(nodeID string) ([]models.LatestTemperature, error) {
	rows, err := r.db.Query(`
		SELECT t.sensor_id, t.temperature, t.position_x, t.position_y, t.timestamp
		FROM temperature_readings t
		INNER JOIN (
			SELECT sensor_id, MAX(timestamp) as max_ts
			FROM temperature_readings
			WHERE node_id = ?
			GROUP BY sensor_id
		) tm ON t.sensor_id = tm.sensor_id AND t.timestamp = tm.max_ts
		WHERE t.node_id = ?
	`, nodeID, nodeID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var temperatures []models.LatestTemperature
	for rows.Next() {
		var temp models.LatestTemperature
		err := rows.Scan(&temp.SensorID, &temp.Temperature, &temp.PositionX, &temp.PositionY, &temp.Timestamp)
		if err != nil {
			return nil, err
		}
		temperatures = append(temperatures, temp)
	}

	return temperatures, nil
}

func (r *ReadingRepository) GetTemperatureHistory(nodeID string, limit int) ([]models.TemperatureReading, error) {
	rows, err := r.db.Query(`
		SELECT id, sensor_id, node_id, temperature, position_x, position_y, timestamp
		FROM temperature_readings
		WHERE node_id = ?
		ORDER BY timestamp DESC
		LIMIT ?
	`, nodeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var readings []models.TemperatureReading
	for rows.Next() {
		var reading models.TemperatureReading
		err := rows.Scan(&reading.ID, &reading.SensorID, &reading.NodeID, &reading.Temperature,
			&reading.PositionX, &reading.PositionY, &reading.Timestamp)
		if err != nil {
			return nil, err
		}
		readings = append(readings, reading)
	}

	return readings, nil
}

func (r *ReadingRepository) UpdateNodeHeartbeat(nodeID string, timestamp int64) error {
	_, err := r.db.Exec(`
		UPDATE nodes 
		SET last_heartbeat = ?, status = 'online', updated_at = ?
		WHERE id = ?
	`, timestamp, timestamp, nodeID)
	return err
}
