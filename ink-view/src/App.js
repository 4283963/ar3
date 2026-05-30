import React, { useState, useEffect, useRef, useCallback } from 'react';
import StoveCanvas from './StoveCanvas';

const TEMPERATURE_RANGES = {
  COLD: { min: 0, max: 180, label: '温度过低', color: '#3b82f6' },
  GOOD: { min: 180, max: 320, label: '温度正好', color: '#22c55e' },
  WARM: { min: 320, max: 380, label: '温度偏高', color: '#f59e0b' },
  HOT: { min: 380, max: 600, label: '温度过高', color: '#ef4444' }
};

const SENSOR_NAMES = {
  'sensor-top-left': '左上传感器',
  'sensor-top-center': '上中传感器',
  'sensor-top-right': '右上传感器',
  'sensor-middle-left': '左中传感器',
  'sensor-center': '中心传感器',
  'sensor-middle-right': '右中传感器',
  'sensor-bottom-left': '左下传感器',
  'sensor-bottom-center': '下中传感器',
  'sensor-bottom-right': '右下传感器'
};

const ACTION_TYPE_LABELS = {
  'close': '🔴 关小风门',
  'open': '🟢 开大风门',
  'hold': '⚪ 保持风门',
  'auto_on': '🟢 自动控制开启',
  'auto_off': '🟡 自动控制关闭'
};

function getTemperatureStatus(temp) {
  const safeTemp = temp == null || isNaN(temp) ? 0 : temp;
  if (safeTemp < TEMPERATURE_RANGES.COLD.max) return 'cold';
  if (safeTemp < TEMPERATURE_RANGES.GOOD.max) return 'good';
  if (safeTemp < TEMPERATURE_RANGES.WARM.max) return 'warn';
  return 'hot';
}

function formatTime(ts) {
  if (!ts) return '--';
  return new Date(ts).toLocaleTimeString('zh-CN');
}

function App() {
  const [temperatures, setTemperatures] = useState([]);
  const [lastUpdate, setLastUpdate] = useState(null);
  const [isOnline, setIsOnline] = useState(true);
  const [useMock, setUseMock] = useState(true);
  const intervalRef = useRef(null);

  const [damperStatus, setDamperStatus] = useState({
    auto_mode_enabled: false,
    current_opening: 100,
    target_opening: 100,
    consecutive_over_limit_count: 0,
    consecutive_over_limit_threshold: 3,
    last_action: '',
    last_action_reason: '',
    last_action_time: 0,
    last_signal_result: ''
  });

  const [teaSeedBatches, setTeaSeedBatches] = useState([]);
  const [damperLogs, setDamperLogs] = useState([]);
  const [manualOpening, setManualOpening] = useState(100);
  const [isToggling, setIsToggling] = useState(false);

  const generateMockData = useCallback(() => {
    const sensors = Object.keys(SENSOR_NAMES).map((id, index) => {
      const positions = [
        { x: 50, y: 50 }, { x: 150, y: 50 }, { x: 250, y: 50 },
        { x: 50, y: 150 }, { x: 150, y: 150 }, { x: 250, y: 150 },
        { x: 50, y: 250 }, { x: 150, y: 250 }, { x: 250, y: 250 }
      ];
      const baseTemp = 200 + Math.random() * 200;
      return {
        sensor_id: id,
        temperature: Math.round(baseTemp * 10) / 10,
        position_x: positions[index].x,
        position_y: positions[index].y,
        timestamp: Date.now()
      };
    });
    return sensors;
  }, []);

  const generateMockDamperStatus = useCallback(() => {
    return {
      auto_mode_enabled: damperStatus.auto_mode_enabled,
      current_opening: damperStatus.current_opening,
      target_opening: damperStatus.target_opening,
      consecutive_over_limit_count: damperStatus.consecutive_over_limit_count,
      consecutive_over_limit_threshold: 3,
      last_action: damperStatus.last_action,
      last_action_reason: damperStatus.last_action_reason,
      last_action_time: damperStatus.last_action_time,
      last_signal_result: damperStatus.last_signal_result
    };
  }, [damperStatus]);

  const generateMockTeaSeedBatches = useCallback(() => {
    const batches = [];
    const baseBatch = Math.floor(Math.random() * 1000);
    for (let i = 0; i < 5; i++) {
      const charRatio = 10 + Math.random() * 15;
      batches.push({
        id: i + 1,
        batch_number: baseBatch - i,
        char_area_ratio: Math.round(charRatio * 10) / 10,
        char_area_threshold: 15.0,
        is_over_limit: charRatio > 15.0,
        start_time: Date.now() - i * 60000,
        created_at: Date.now() - i * 60000
      });
    }
    return batches;
  }, []);

  const fetchTemperatures = useCallback(async () => {
    if (useMock) {
      const mockData = generateMockData();
      setTemperatures(mockData);
      setLastUpdate(new Date());
      setIsOnline(true);
      return;
    }

    try {
      const response = await fetch('/api/temperatures/latest');
      const data = await response.json();
      if (data.status === 'success') {
        setTemperatures(data.data);
        setLastUpdate(new Date());
        setIsOnline(true);
      }
    } catch (error) {
      console.error('Failed to fetch temperatures:', error);
      setIsOnline(false);
    }
  }, [useMock, generateMockData]);

  const fetchDamperStatus = useCallback(async () => {
    if (useMock) {
      const mockStatus = generateMockDamperStatus();
      setDamperStatus(mockStatus);
      return;
    }

    try {
      const response = await fetch('/api/damper/status');
      const data = await response.json();
      if (data.status === 'success') {
        setDamperStatus(data.data);
        setManualOpening(data.data.current_opening);
      }
    } catch (error) {
      console.error('Failed to fetch damper status:', error);
    }
  }, [useMock, generateMockDamperStatus]);

  const fetchTeaSeedBatches = useCallback(async () => {
    if (useMock) {
      const mockBatches = generateMockTeaSeedBatches();
      setTeaSeedBatches(mockBatches);
      return;
    }

    try {
      const response = await fetch('/api/tea-seed/batches?limit=10');
      const data = await response.json();
      if (data.status === 'success') {
        setTeaSeedBatches(data.data);
      }
    } catch (error) {
      console.error('Failed to fetch tea seed batches:', error);
    }
  }, [useMock, generateMockTeaSeedBatches]);

  const fetchDamperLogs = useCallback(async () => {
    if (useMock) {
      setDamperLogs([]);
      return;
    }

    try {
      const response = await fetch('/api/damper/logs?limit=10');
      const data = await response.json();
      if (data.status === 'success') {
        setDamperLogs(data.data);
      }
    } catch (error) {
      console.error('Failed to fetch damper logs:', error);
    }
  }, [useMock]);

  const toggleAutoMode = async () => {
    if (isToggling) return;
    setIsToggling(true);

    const newValue = !damperStatus.auto_mode_enabled;

    if (useMock) {
      setDamperStatus(prev => ({
        ...prev,
        auto_mode_enabled: newValue,
        last_action: newValue ? 'auto_on' : 'auto_off',
        last_action_reason: newValue ? '手动开启自动控制' : '手动关闭自动控制',
        last_action_time: Date.now()
      }));
      setIsToggling(false);
      return;
    }

    try {
      const response = await fetch('/api/damper/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          auto_mode_enabled: newValue,
          operator: 'web_user'
        })
      });
      const data = await response.json();
      if (data.status === 'success') {
        fetchDamperStatus();
        fetchDamperLogs();
      }
    } catch (error) {
      console.error('Failed to toggle auto mode:', error);
    }
    setIsToggling(false);
  };

  const handleManualDamperChange = async (e) => {
    const value = parseFloat(e.target.value);
    setManualOpening(value);

    if (useMock) {
      setDamperStatus(prev => ({
        ...prev,
        current_opening: value,
        target_opening: value,
        last_action: value > prev.current_opening ? 'open' : 'close',
        last_action_reason: '手动调节风门',
        last_action_time: Date.now()
      }));
      return;
    }

    try {
      await fetch('/api/damper/control', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({
          target_opening: value,
          operator: 'web_user'
        })
      });
      fetchDamperStatus();
      fetchDamperLogs();
    } catch (error) {
      console.error('Failed to adjust damper:', error);
    }
  };

  useEffect(() => {
    fetchTemperatures();
    fetchDamperStatus();
    fetchTeaSeedBatches();
    fetchDamperLogs();

    intervalRef.current = setInterval(() => {
      fetchTemperatures();
      fetchDamperStatus();
    }, 2000);

    return () => {
      if (intervalRef.current) {
        clearInterval(intervalRef.current);
      }
    };
  }, [fetchTemperatures, fetchDamperStatus, fetchTeaSeedBatches, fetchDamperLogs]);

  useEffect(() => {
    fetchTeaSeedBatches();
    fetchDamperLogs();
  }, [damperStatus.auto_mode_enabled]);

  const stats = temperatures.length > 0 ? {
    avg: Math.round(temperatures.reduce((sum, t) => sum + t.temperature, 0) / temperatures.length * 10) / 10,
    max: Math.round(Math.max(...temperatures.map(t => t.temperature)) * 10) / 10,
    min: Math.round(Math.min(...temperatures.map(t => t.temperature)) * 10) / 10,
    count: temperatures.length
  } : { avg: 0, max: 0, min: 0, count: 0 };

  const isWarning = damperStatus.consecutive_over_limit_count > 0;
  const consecutiveText = isWarning
    ? `⚠️ 连续 ${damperStatus.consecutive_over_limit_count}/${damperStatus.consecutive_over_limit_threshold} 锅焦黑超标`
    : `✅ 正常 · 连续 ${damperStatus.consecutive_over_limit_count}/${damperStatus.consecutive_over_limit_threshold} 锅`;

  return (
    <div className="app">
      <header className="header">
        <h1>徽墨烧烟温度监控系统</h1>
        <p>集烟盅内部温度实时监测 · 一号烧烟房</p>
      </header>

      <div className="damper-control-panel">
        <div className="damper-control-header">
          <span className="damper-icon">🔥</span>
          <h2>一键自动风门控制</h2>
        </div>

        <div className={`consecutive-warning ${!isWarning ? 'normal' : ''}`}>
          <span className="consecutive-warning-icon">{isWarning ? '⚠️' : '✅'}</span>
          <span className="consecutive-warning-text">{consecutiveText}</span>
        </div>

        <div className="auto-mode-section">
          <span className="auto-mode-label">自动减小风量（连续{damperStatus.consecutive_over_limit_threshold}锅超标自动关小风门）</span>
          <label className="auto-mode-toggle">
            <input
              type="checkbox"
              checked={damperStatus.auto_mode_enabled}
              onChange={toggleAutoMode}
              disabled={isToggling}
            />
            <span className="auto-mode-slider"></span>
          </label>
          <span className={`auto-mode-status ${damperStatus.auto_mode_enabled ? 'enabled' : 'disabled'}`}>
            {damperStatus.auto_mode_enabled ? '已开启' : '已关闭'}
          </span>
        </div>

        <div className="damper-visual">
          <div className="damper-bar-container">
            <div
              className="damper-bar-fill"
              style={{ width: `${damperStatus.current_opening}%` }}
            ></div>
          </div>
          <div className="damper-opening-value">
            {damperStatus.current_opening.toFixed(0)}%
          </div>
        </div>

        <div className="manual-control">
          <span className="manual-control-label">手动调节风门开度</span>
          <input
            type="range"
            min="20"
            max="100"
            value={manualOpening}
            onChange={handleManualDamperChange}
            className="manual-slider"
          />
        </div>

        {damperStatus.last_action_reason && (
          <div className="consecutive-warning normal" style={{ marginTop: '16px' }}>
            <span className="consecutive-warning-icon">📝</span>
            <div>
              <div className="consecutive-warning-text">
                {ACTION_TYPE_LABELS[damperStatus.last_action] || damperStatus.last_action}
              </div>
              <div style={{ fontSize: '0.75rem', color: '#8892b0', marginTop: '4px' }}>
                {damperStatus.last_action_reason} · {formatTime(damperStatus.last_action_time)}
              </div>
            </div>
          </div>
        )}
      </div>

      <div className="main-content">
        <div className="canvas-container">
          <div className="canvas-header">
            <h2>🔥 集烟灶剖面图</h2>
            <span className={`status-badge ${isOnline ? 'online' : 'offline'}`}>
              {isOnline ? '● 在线' : '● 离线'}
            </span>
          </div>
          <StoveCanvas temperatures={temperatures} />
          <p className="update-time">
            最后更新: {lastUpdate ? lastUpdate.toLocaleTimeString('zh-CN') : '--'}
          </p>
        </div>

        <div className="sidebar">
          <div className="panel">
            <h3>📊 统计数据</h3>
            <div className="stats-grid">
              <div className="stat-item">
                <div className="stat-value">{stats.avg}°</div>
                <div className="stat-label">平均温度</div>
              </div>
              <div className="stat-item">
                <div className="stat-value">{stats.max}°</div>
                <div className="stat-label">最高温度</div>
              </div>
              <div className="stat-item">
                <div className="stat-value">{stats.min}°</div>
                <div className="stat-label">最低温度</div>
              </div>
              <div className="stat-item">
                <div className="stat-value">{stats.count}</div>
                <div className="stat-label">传感器数量</div>
              </div>
            </div>
          </div>

          <div className="tea-seed-panel">
            <h3>🌰 茶籽焦黑监测</h3>
            <div className="tea-seed-batch-list">
              {teaSeedBatches.map((batch) => (
                <div
                  key={batch.id}
                  className={`tea-seed-batch-item ${batch.is_over_limit ? 'over-limit' : ''}`}
                >
                  <div className="batch-info">
                    <span className="batch-number">#{batch.batch_number} 锅</span>
                    <span className="batch-time">{formatTime(batch.start_time)}</span>
                  </div>
                  <div className="batch-char-ratio">
                    <span className={`ratio-value ${batch.is_over_limit ? 'over-limit' : 'normal'}`}>
                      {batch.char_area_ratio.toFixed(1)}%
                    </span>
                    <span className="ratio-label">焦黑面积 / 阈值 {batch.char_area_threshold}%</span>
                  </div>
                </div>
              ))}
            </div>
          </div>

          {damperLogs.length > 0 && (
            <div className="panel">
              <h3>📋 风门操作记录</h3>
              <div style={{ maxHeight: '200px', overflowY: 'auto' }}>
                {damperLogs.map((log) => (
                  <div key={log.id} className="damper-log-item">
                    <div className={`damper-log-action ${log.action_type}`}>
                      {ACTION_TYPE_LABELS[log.action_type] || log.action_type}
                      {' '}
                      {log.from_opening.toFixed(0)}% → {log.to_opening.toFixed(0)}%
                    </div>
                    <div className="damper-log-reason">
                      {log.reason} · {formatTime(log.created_at)}
                    </div>
                  </div>
                ))}
              </div>
            </div>
          )}

          <div className="panel">
            <h3>🎨 温度图例</h3>
            <div className="legend">
              {Object.entries(TEMPERATURE_RANGES).map(([key, value]) => (
                <div className="legend-item" key={key}>
                  <div className="legend-color" style={{ backgroundColor: value.color }}></div>
                  <div className="legend-info">
                    <div className="legend-label">{value.label}</div>
                    <div className="legend-range">{value.min}°C - {value.max}°C</div>
                  </div>
                </div>
              ))}
            </div>
          </div>

          <div className="panel">
            <h3>🌡️ 传感器详情</h3>
            <div className="sensor-list">
              {temperatures.map((sensor) => {
                const status = getTemperatureStatus(sensor.temperature);
                return (
                  <div className={`sensor-item ${status}`} key={sensor.sensor_id}>
                    <span className="sensor-name">
                      {SENSOR_NAMES[sensor.sensor_id] || sensor.sensor_id}
                    </span>
                    <span className={`sensor-temp ${status}`}>
                      {sensor.temperature.toFixed(1)}°C
                    </span>
                  </div>
                );
              })}
            </div>
          </div>

          <button
            onClick={() => setUseMock(!useMock)}
            style={{
              padding: '12px 20px',
              background: useMock ? '#f59e0b' : '#22c55e',
              color: 'white',
              border: 'none',
              borderRadius: '10px',
              cursor: 'pointer',
              fontWeight: '600',
              fontSize: '0.9rem'
            }}
          >
            {useMock ? '📱 使用模拟数据' : '🗄️ 使用真实API'}
          </button>
        </div>
      </div>
    </div>
  );
}

export default App;
