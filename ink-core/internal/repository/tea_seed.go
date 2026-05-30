package repository

import (
	"database/sql"
	"fmt"
	"log"
	"strings"

	"ink-core/pkg/models"
)

type TeaSeedRepository struct {
	db *sql.DB
}

func NewTeaSeedRepository(db *sql.DB) *TeaSeedRepository {
	return &TeaSeedRepository{db: db}
}

func (r *TeaSeedRepository) InsertBatch(req models.TeaSeedBatchRequest) (int64, error) {
	isOverLimit := req.CharAreaRatio > req.CharAreaThreshold
	now := req.StartTime
	if now == 0 {
		now = 0
	}

	result, err := r.db.Exec(`
		INSERT INTO tea_seed_batches 
		(node_id, batch_number, batch_weight, char_area_ratio, char_area_threshold, 
		 is_over_limit, status, start_time, created_at)
		VALUES (?, ?, ?, ?, ?, ?, 'completed', ?, ?)
	`, req.NodeID, req.BatchNumber, req.BatchWeight, req.CharAreaRatio, req.CharAreaThreshold,
		isOverLimit, now, now)
	if err != nil {
		return 0, err
	}

	id, _ := result.LastInsertId()
	log.Printf("Inserted tea seed batch #%d for node %s, char ratio: %.2f%%, over limit: %v",
		req.BatchNumber, req.NodeID, req.CharAreaRatio, isOverLimit)

	return id, nil
}

func (r *TeaSeedRepository) GetRecentBatches(nodeID string, limit int) ([]models.TeaSeedBatch, error) {
	rows, err := r.db.Query(`
		SELECT id, node_id, batch_number, batch_weight, char_area_ratio, 
		       char_area_threshold, is_over_limit, status, start_time, end_time, created_at
		FROM tea_seed_batches
		WHERE node_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, nodeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var batches []models.TeaSeedBatch
	for rows.Next() {
		var b models.TeaSeedBatch
		var endTime sql.NullInt64
		err := rows.Scan(&b.ID, &b.NodeID, &b.BatchNumber, &b.BatchWeight, &b.CharAreaRatio,
			&b.CharAreaThreshold, &b.IsOverLimit, &b.Status, &b.StartTime, &endTime, &b.CreatedAt)
		if err != nil {
			return nil, err
		}
		if endTime.Valid {
			b.EndTime = endTime.Int64
		}
		batches = append(batches, b)
	}

	return batches, nil
}

func (r *TeaSeedRepository) GetConsecutiveOverLimitCount(nodeID string, threshold int) (int, []int64, error) {
	rows, err := r.db.Query(`
		SELECT id, is_over_limit
		FROM tea_seed_batches
		WHERE node_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, nodeID, threshold)
	if err != nil {
		return 0, nil, err
	}
	defer rows.Close()

	var results []struct {
		id          int64
		isOverLimit bool
	}
	for rows.Next() {
		var r struct {
			id          int64
			isOverLimit bool
		}
		err := rows.Scan(&r.id, &r.isOverLimit)
		if err != nil {
			return 0, nil, err
		}
		results = append(results, r)
	}

	count := 0
	var batchIDs []int64
	for _, r := range results {
		if r.isOverLimit {
			count++
			batchIDs = append(batchIDs, r.id)
		} else {
			break
		}
	}

	return count, batchIDs, nil
}

type DamperRepository struct {
	db *sql.DB
}

func NewDamperRepository(db *sql.DB) *DamperRepository {
	return &DamperRepository{db: db}
}

func (r *DamperRepository) GetControl(nodeID string) (*models.DamperControl, error) {
	row := r.db.QueryRow(`
		SELECT id, node_id, auto_mode_enabled, current_opening, target_opening,
		       min_opening, max_opening, step_down, step_up,
		       consecutive_over_limit_count, consecutive_over_limit_threshold,
		       last_action, last_action_reason, last_action_time,
		       last_signal_sent_time, last_signal_result, created_at, updated_at
		FROM damper_controls
		WHERE node_id = ?
	`, nodeID)

	var c models.DamperControl
	var lastAction, lastActionReason, lastSignalResult sql.NullString
	var lastActionTime, lastSignalSentTime sql.NullInt64

	err := row.Scan(&c.ID, &c.NodeID, &c.AutoModeEnabled, &c.CurrentOpening, &c.TargetOpening,
		&c.MinOpening, &c.MaxOpening, &c.StepDown, &c.StepUp,
		&c.ConsecutiveOverLimitCount, &c.ConsecutiveOverLimitThreshold,
		&lastAction, &lastActionReason, &lastActionTime,
		&lastSignalSentTime, &lastSignalResult, &c.CreatedAt, &c.UpdatedAt)
	if err != nil {
		return nil, err
	}

	if lastAction.Valid {
		c.LastAction = lastAction.String
	}
	if lastActionReason.Valid {
		c.LastActionReason = lastActionReason.String
	}
	if lastActionTime.Valid {
		c.LastActionTime = lastActionTime.Int64
	}
	if lastSignalSentTime.Valid {
		c.LastSignalSentTime = lastSignalSentTime.Int64
	}
	if lastSignalResult.Valid {
		c.LastSignalResult = lastSignalResult.String
	}

	return &c, nil
}

func (r *DamperRepository) UpdateAutoMode(nodeID string, enabled bool, operator string, now int64) error {
	actionType := "auto_off"
	reason := "手动关闭自动控制"
	if enabled {
		actionType = "auto_on"
		reason = "手动开启自动控制"
	}

	tx, err := r.db.Begin()
	if err != nil {
		return err
	}

	control, err := r.GetControl(nodeID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`
		UPDATE damper_controls 
		SET auto_mode_enabled = ?, last_action = ?, last_action_reason = ?, 
		    last_action_time = ?, updated_at = ?
		WHERE node_id = ?
	`, enabled, actionType, reason, now, now, nodeID)
	if err != nil {
		tx.Rollback()
		return err
	}

	_, err = tx.Exec(`
		INSERT INTO damper_action_logs
		(node_id, action_type, from_opening, to_opening, reason, signal_sent, operator, created_at)
		VALUES (?, ?, ?, ?, ?, FALSE, ?, ?)
	`, nodeID, actionType, control.CurrentOpening, control.CurrentOpening, reason, operator, now)
	if err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("Damper auto mode %s for node %s by %s",
		map[bool]string{true: "enabled", false: "disabled"}[enabled], nodeID, operator)
	return nil
}

func (r *DamperRepository) AdjustDamper(nodeID string, newOpening float64, reason string,
	consecutiveCount int, batchIDs []int64, now int64) (string, error) {

	tx, err := r.db.Begin()
	if err != nil {
		return "", err
	}

	control, err := r.GetControl(nodeID)
	if err != nil {
		tx.Rollback()
		return "", err
	}

	fromOpening := control.CurrentOpening
	actionType := "hold"
	if newOpening > fromOpening {
		actionType = "open"
	} else if newOpening < fromOpening {
		actionType = "close"
	}

	newOpening = clamp(newOpening, control.MinOpening, control.MaxOpening)

	batchIDStr := ""
	if len(batchIDs) > 0 {
		idStrs := make([]string, len(batchIDs))
		for i, id := range batchIDs {
			idStrs[i] = fmt.Sprintf("%d", id)
		}
		batchIDStr = strings.Join(idStrs, ",")
	}

	signalResult := r.sendDamperSignal(nodeID, newOpening, actionType, reason, now)

	_, err = tx.Exec(`
		UPDATE damper_controls 
		SET current_opening = ?, target_opening = ?, 
		    consecutive_over_limit_count = ?,
		    last_action = ?, last_action_reason = ?, last_action_time = ?,
		    last_signal_sent_time = ?, last_signal_result = ?, updated_at = ?
		WHERE node_id = ?
	`, newOpening, newOpening, consecutiveCount,
		actionType, reason, now, now, signalResult, now, nodeID)
	if err != nil {
		tx.Rollback()
		return "", err
	}

	_, err = tx.Exec(`
		INSERT INTO damper_action_logs
		(node_id, action_type, from_opening, to_opening, reason, consecutive_count, 
		 batch_ids, signal_sent, signal_result, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, TRUE, ?, ?)
	`, nodeID, actionType, fromOpening, newOpening, reason, consecutiveCount,
		batchIDStr, signalResult, now)
	if err != nil {
		tx.Rollback()
		return "", err
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}

	log.Printf("Damper adjusted: %.1f%% -> %.1f%% (action: %s) for node %s, reason: %s, signal: %s",
		fromOpening, newOpening, actionType, nodeID, reason, signalResult)

	return signalResult, nil
}

func (r *DamperRepository) UpdateConsecutiveCount(nodeID string, count int, now int64) error {
	_, err := r.db.Exec(`
		UPDATE damper_controls 
		SET consecutive_over_limit_count = ?, updated_at = ?
		WHERE node_id = ?
	`, count, now, nodeID)
	return err
}

func (r *DamperRepository) ResetConsecutiveCount(nodeID string, now int64) error {
	_, err := r.db.Exec(`
		UPDATE damper_controls 
		SET consecutive_over_limit_count = 0, updated_at = ?
		WHERE node_id = ?
	`, now, nodeID)
	return err
}

func (r *DamperRepository) GetActionLogs(nodeID string, limit int) ([]models.DamperActionLog, error) {
	rows, err := r.db.Query(`
		SELECT id, node_id, action_type, from_opening, to_opening, reason,
		       consecutive_count, batch_ids, signal_sent, signal_result, operator, created_at
		FROM damper_action_logs
		WHERE node_id = ?
		ORDER BY created_at DESC
		LIMIT ?
	`, nodeID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.DamperActionLog
	for rows.Next() {
		var l models.DamperActionLog
		var consecutiveCount sql.NullInt64
		var batchIDs, signalResult, operator sql.NullString

		err := rows.Scan(&l.ID, &l.NodeID, &l.ActionType, &l.FromOpening, &l.ToOpening, &l.Reason,
			&consecutiveCount, &batchIDs, &l.SignalSent, &signalResult, &operator, &l.CreatedAt)
		if err != nil {
			return nil, err
		}

		if consecutiveCount.Valid {
			l.ConsecutiveCount = int(consecutiveCount.Int64)
		}
		if batchIDs.Valid {
			l.BatchIDs = batchIDs.String
		}
		if signalResult.Valid {
			l.SignalResult = signalResult.String
		}
		if operator.Valid {
			l.Operator = operator.String
		}

		logs = append(logs, l)
	}

	return logs, nil
}

func (r *DamperRepository) sendDamperSignal(nodeID string, targetOpening float64, actionType, reason string, now int64) string {
	signal := models.DamperSignal{
		DamperID:      fmt.Sprintf("damper-%s", nodeID),
		TargetOpening: targetOpening,
		ActionType:    actionType,
		Reason:        reason,
		Timestamp:     now,
	}

	log.Printf("[DAMPER SIGNAL] Sending to %s: opening=%.1f%%, action=%s, reason=%s",
		signal.DamperID, signal.TargetOpening, signal.ActionType, signal.Reason)

	return "success_mock"
}

func clamp(value, min, max float64) float64 {
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
