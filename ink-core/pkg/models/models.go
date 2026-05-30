package models

type SensorReading struct {
	SensorID    string  `json:"sensor_id"`
	Temperature float64 `json:"temperature"`
	Timestamp   int64   `json:"timestamp"`
	PositionX   float64 `json:"position_x"`
	PositionY   float64 `json:"position_y"`
}

type ReadingRequest struct {
	NodeID   string          `json:"node_id"`
	Readings []SensorReading `json:"readings"`
}

type Node struct {
	ID            string `json:"id"`
	Name          string `json:"name"`
	Location      string `json:"location"`
	Status        string `json:"status"`
	LastHeartbeat int64  `json:"last_heartbeat"`
	CreatedAt     int64  `json:"created_at"`
	UpdatedAt     int64  `json:"updated_at"`
}

type Sensor struct {
	ID        string  `json:"id"`
	NodeID    string  `json:"node_id"`
	PositionX float64 `json:"position_x"`
	PositionY float64 `json:"position_y"`
	Name      string  `json:"name"`
	CreatedAt int64   `json:"created_at"`
}

type TemperatureReading struct {
	ID          int64   `json:"id"`
	SensorID    string  `json:"sensor_id"`
	NodeID      string  `json:"node_id"`
	Temperature float64 `json:"temperature"`
	PositionX   float64 `json:"position_x"`
	PositionY   float64 `json:"position_y"`
	Timestamp   int64   `json:"timestamp"`
}

type LatestTemperature struct {
	SensorID    string  `json:"sensor_id"`
	Temperature float64 `json:"temperature"`
	PositionX   float64 `json:"position_x"`
	PositionY   float64 `json:"position_y"`
	Timestamp   int64   `json:"timestamp"`
}

type TeaSeedBatch struct {
	ID                int64   `json:"id"`
	NodeID            string  `json:"node_id"`
	BatchNumber       int     `json:"batch_number"`
	BatchWeight       float64 `json:"batch_weight"`
	CharAreaRatio     float64 `json:"char_area_ratio"`
	CharAreaThreshold float64 `json:"char_area_threshold"`
	IsOverLimit       bool    `json:"is_over_limit"`
	Status            string  `json:"status"`
	StartTime         int64   `json:"start_time"`
	EndTime           int64   `json:"end_time,omitempty"`
	CreatedAt         int64   `json:"created_at"`
}

type TeaSeedBatchRequest struct {
	NodeID            string  `json:"node_id"`
	BatchNumber       int     `json:"batch_number"`
	BatchWeight       float64 `json:"batch_weight"`
	CharAreaRatio     float64 `json:"char_area_ratio"`
	CharAreaThreshold float64 `json:"char_area_threshold"`
	StartTime         int64   `json:"start_time"`
}

type DamperControl struct {
	ID                           int64   `json:"id"`
	NodeID                       string  `json:"node_id"`
	AutoModeEnabled              bool    `json:"auto_mode_enabled"`
	CurrentOpening               float64 `json:"current_opening"`
	TargetOpening                float64 `json:"target_opening"`
	MinOpening                   float64 `json:"min_opening"`
	MaxOpening                   float64 `json:"max_opening"`
	StepDown                     float64 `json:"step_down"`
	StepUp                       float64 `json:"step_up"`
	ConsecutiveOverLimitCount    int     `json:"consecutive_over_limit_count"`
	ConsecutiveOverLimitThreshold int    `json:"consecutive_over_limit_threshold"`
	LastAction                   string  `json:"last_action,omitempty"`
	LastActionReason             string  `json:"last_action_reason,omitempty"`
	LastActionTime               int64   `json:"last_action_time,omitempty"`
	LastSignalSentTime           int64   `json:"last_signal_sent_time,omitempty"`
	LastSignalResult             string  `json:"last_signal_result,omitempty"`
	CreatedAt                    int64   `json:"created_at"`
	UpdatedAt                    int64   `json:"updated_at"`
}

type DamperControlRequest struct {
	NodeID          string `json:"node_id"`
	AutoModeEnabled *bool  `json:"auto_mode_enabled,omitempty"`
	TargetOpening   *float64 `json:"target_opening,omitempty"`
	Operator        string `json:"operator,omitempty"`
}

type DamperActionLog struct {
	ID               int64   `json:"id"`
	NodeID           string  `json:"node_id"`
	ActionType       string  `json:"action_type"`
	FromOpening      float64 `json:"from_opening"`
	ToOpening        float64 `json:"to_opening"`
	Reason           string  `json:"reason"`
	ConsecutiveCount int     `json:"consecutive_count,omitempty"`
	BatchIDs         string  `json:"batch_ids,omitempty"`
	SignalSent       bool    `json:"signal_sent"`
	SignalResult     string  `json:"signal_result,omitempty"`
	Operator         string  `json:"operator,omitempty"`
	CreatedAt        int64   `json:"created_at"`
}

type DamperStatusResponse struct {
	AutoModeEnabled              bool    `json:"auto_mode_enabled"`
	CurrentOpening               float64 `json:"current_opening"`
	TargetOpening                float64 `json:"target_opening"`
	ConsecutiveOverLimitCount    int     `json:"consecutive_over_limit_count"`
	ConsecutiveOverLimitThreshold int    `json:"consecutive_over_limit_threshold"`
	LastAction                   string  `json:"last_action,omitempty"`
	LastActionReason             string  `json:"last_action_reason,omitempty"`
	LastActionTime               int64   `json:"last_action_time,omitempty"`
	LastSignalResult             string  `json:"last_signal_result,omitempty"`
}

type DamperSignal struct {
	DamperID      string  `json:"damper_id"`
	TargetOpening float64 `json:"target_opening"`
	ActionType    string  `json:"action_type"`
	Reason        string  `json:"reason"`
	Timestamp     int64   `json:"timestamp"`
}
