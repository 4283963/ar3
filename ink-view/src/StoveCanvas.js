import React, { useRef, useEffect } from 'react';

const TEMP_MIN = 0;
const TEMP_MAX = 600;
const EPS = 0.001;

const COLOR_STOPS = [
  { temp: 0,   r: 59,  g: 130, b: 246 },
  { temp: 180, r: 59,  g: 130, b: 246 },
  { temp: 250, r: 34,  g: 197, b: 94  },
  { temp: 320, r: 34,  g: 197, b: 94  },
  { temp: 350, r: 245, g: 158, b: 11  },
  { temp: 380, r: 245, g: 158, b: 11  },
  { temp: 420, r: 239, g: 68,  b: 68  },
  { temp: 600, r: 239, g: 68,  b: 68  },
];

function clampTemp(temp) {
  return Math.max(TEMP_MIN, Math.min(TEMP_MAX, temp == null || isNaN(temp) ? TEMP_MIN : temp));
}

function lerp(a, b, t) {
  return a + (b - a) * t;
}

function getTemperatureRGB(temp) {
  const safeTemp = clampTemp(temp);

  let lo = COLOR_STOPS[0];
  let hi = COLOR_STOPS[COLOR_STOPS.length - 1];

  for (let i = 0; i < COLOR_STOPS.length - 1; i++) {
    if (safeTemp >= COLOR_STOPS[i].temp && safeTemp <= COLOR_STOPS[i + 1].temp) {
      lo = COLOR_STOPS[i];
      hi = COLOR_STOPS[i + 1];
      break;
    }
  }

  const range = Math.max(EPS, hi.temp - lo.temp);
  const t = (safeTemp - lo.temp) / range;

  return {
    r: Math.max(0, Math.round(lerp(lo.r, hi.r, t))),
    g: Math.max(0, Math.round(lerp(lo.g, hi.g, t))),
    b: Math.max(0, Math.round(lerp(lo.b, hi.b, t))),
  };
}

function getTemperatureColor(temp) {
  const { r, g, b } = getTemperatureRGB(temp);
  return `rgb(${r}, ${g}, ${b})`;
}

function getTemperatureColorRGBA(temp, alpha) {
  const { r, g, b } = getTemperatureRGB(temp);
  const safeAlpha = Math.max(EPS, Math.min(1, alpha == null || isNaN(alpha) ? EPS : alpha));
  return `rgba(${r}, ${g}, ${b}, ${safeAlpha})`;
}

function safeRadius(value, minVal) {
  return Math.max(minVal || EPS, value == null || isNaN(value) ? (minVal || EPS) : value);
}

function StoveCanvas({ temperatures }) {
  const canvasRef = useRef(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;

    const ctx = canvas.getContext('2d');
    const width = canvas.width;
    const height = canvas.height;

    ctx.clearRect(0, 0, width, height);

    const bgGradient = ctx.createLinearGradient(0, 0, 0, height);
    bgGradient.addColorStop(0, '#1a1a2e');
    bgGradient.addColorStop(1, '#0f0f1a');
    ctx.fillStyle = bgGradient;
    ctx.fillRect(0, 0, width, height);

    const stoveX = 80;
    const stoveY = 60;
    const stoveWidth = width - 160;
    const stoveHeight = height - 120;

    drawStoveStructure(ctx, stoveX, stoveY, stoveWidth, stoveHeight);
    drawFlames(ctx, stoveX, stoveY, stoveWidth, stoveHeight);
    drawSmoke(ctx, stoveX, stoveY, stoveWidth, stoveHeight);

    const tempMap = {};
    temperatures.forEach(t => {
      tempMap[`${t.position_x},${t.position_y}`] = t.temperature;
    });

    drawTemperatureZones(ctx, tempMap, stoveX, stoveY, stoveWidth, stoveHeight);
    drawGrid(ctx, stoveX, stoveY, stoveWidth, stoveHeight);
    drawSensorPoints(ctx, temperatures);
    drawLabels(ctx, stoveX, stoveY, stoveWidth, stoveHeight);

  }, [temperatures]);

  return (
    <canvas
      ref={canvasRef}
      width={700}
      height={500}
      className="stove-canvas"
    />
  );
}

function drawStoveStructure(ctx, x, y, w, h) {
  ctx.save();

  const outerGradient = ctx.createLinearGradient(x, y, x + w, y + h);
  outerGradient.addColorStop(0, '#4a3728');
  outerGradient.addColorStop(0.5, '#6b4423');
  outerGradient.addColorStop(1, '#4a3728');

  ctx.strokeStyle = '#8b6914';
  ctx.lineWidth = 8;
  ctx.strokeRect(x - 10, y - 10, w + 20, h + 20);
  ctx.fillStyle = outerGradient;
  ctx.fillRect(x - 10, y - 10, w + 20, h + 20);

  const innerGradient = ctx.createLinearGradient(x, y, x, y + h);
  innerGradient.addColorStop(0, '#1a0f0a');
  innerGradient.addColorStop(0.3, '#2d1810');
  innerGradient.addColorStop(0.7, '#3d2015');
  innerGradient.addColorStop(1, '#1a0f0a');

  ctx.fillStyle = innerGradient;
  ctx.fillRect(x, y, w, h);

  for (let i = 0; i < 10; i++) {
    const brickY = y + i * (h / 10);
    const alpha = Math.max(EPS, 0.1 + i * 0.02);
    ctx.strokeStyle = `rgba(139, 90, 43, ${alpha})`;
    ctx.lineWidth = 1;
    ctx.beginPath();
    ctx.moveTo(x, brickY);
    ctx.lineTo(x + w, brickY);
    ctx.stroke();
  }

  ctx.restore();
}

function drawFlames(ctx, x, y, w, h) {
  ctx.save();

  const flameCount = 5;
  const flameWidth = w / (flameCount + 1);

  for (let i = 0; i < flameCount; i++) {
    const flameX = x + (i + 1) * flameWidth;
    const flameHeight = Math.max(20, h * 0.4 + Math.random() * 20);

    const innerR = safeRadius(0, 1);
    const outerR = safeRadius(flameHeight, 20);

    const gradient = ctx.createRadialGradient(
      flameX, y + h - 20,
      innerR,
      flameX, y + h - 20,
      outerR
    );
    gradient.addColorStop(0, 'rgba(255, 200, 50, 0.8)');
    gradient.addColorStop(0.3, 'rgba(255, 100, 30, 0.6)');
    gradient.addColorStop(0.6, 'rgba(255, 50, 20, 0.4)');
    gradient.addColorStop(1, 'rgba(255, 0, 0, 0.05)');

    ctx.fillStyle = gradient;
    ctx.beginPath();
    ctx.ellipse(flameX, y + h - 20, Math.max(5, flameWidth * 0.6), flameHeight, 0, 0, Math.PI * 2);
    ctx.fill();
  }

  ctx.restore();
}

function drawSmoke(ctx, x, y, w, h) {
  ctx.save();

  for (let i = 0; i < 8; i++) {
    const smokeX = x + w * 0.2 + i * (w * 0.1);
    const smokeY = y + h * 0.1;
    const smokeRadius = safeRadius(15 + Math.random() * 10, 5);

    const gradient = ctx.createRadialGradient(
      smokeX, smokeY,
      safeRadius(0, 1),
      smokeX, smokeY,
      smokeRadius
    );
    gradient.addColorStop(0, 'rgba(50, 50, 50, 0.4)');
    gradient.addColorStop(1, 'rgba(30, 30, 30, 0.05)');

    ctx.fillStyle = gradient;
    ctx.beginPath();
    ctx.arc(smokeX, smokeY, smokeRadius, 0, Math.PI * 2);
    ctx.fill();
  }

  ctx.restore();
}

function drawGrid(ctx, x, y, w, h) {
  ctx.save();
  ctx.strokeStyle = 'rgba(255, 215, 0, 0.1)';
  ctx.lineWidth = 1;

  for (let i = 0; i <= 3; i++) {
    const gridY = y + (i + 1) * (h / 4);
    ctx.beginPath();
    ctx.moveTo(x, gridY);
    ctx.lineTo(x + w, gridY);
    ctx.stroke();
  }

  for (let i = 0; i <= 3; i++) {
    const gridX = x + (i + 1) * (w / 4);
    ctx.beginPath();
    ctx.moveTo(gridX, y);
    ctx.lineTo(gridX, y + h);
    ctx.stroke();
  }

  ctx.restore();
}

function drawTemperatureZones(ctx, tempMap, stoveX, stoveY, stoveW, stoveH) {
  ctx.save();

  const cellW = stoveW / 3;
  const cellH = stoveH / 3;

  for (let row = 0; row < 3; row++) {
    for (let col = 0; col < 3; col++) {
      const cellX = stoveX + col * cellW;
      const cellY = stoveY + row * cellH;

      const posX = 50 + col * 100;
      const posY = 50 + row * 100;
      const temp = tempMap[`${posX},${posY}`] ?? 200;

      const gradient = ctx.createRadialGradient(
        cellX + cellW / 2, cellY + cellH / 2, safeRadius(0, 1),
        cellX + cellW / 2, cellY + cellH / 2, safeRadius(cellW * 0.7, 10)
      );

      gradient.addColorStop(0, getTemperatureColorRGBA(temp, 0.45));
      gradient.addColorStop(0.6, getTemperatureColorRGBA(temp, 0.25));
      gradient.addColorStop(1, getTemperatureColorRGBA(temp, 0.08));

      ctx.fillStyle = gradient;
      ctx.fillRect(cellX, cellY, cellW, cellH);

      ctx.strokeStyle = getTemperatureColorRGBA(temp, 0.6);
      ctx.lineWidth = 2;
      ctx.strokeRect(cellX, cellY, cellW, cellH);
    }
  }

  ctx.restore();
}

function drawSensorPoints(ctx, temperatures) {
  ctx.save();

  temperatures.forEach((sensor) => {
    const safeTemp = clampTemp(sensor.temperature);
    const sx = sensor.position_x ?? 0;
    const sy = sensor.position_y ?? 0;
    const x = 80 + (sx / 300) * 540;
    const y = 60 + (sy / 300) * 380;
    const color = getTemperatureColor(safeTemp);

    const glowRadius = safeRadius(35, 10);
    const glowGradient = ctx.createRadialGradient(x, y, safeRadius(0, 1), x, y, glowRadius);
    glowGradient.addColorStop(0, getTemperatureColorRGBA(safeTemp, 0.7));
    glowGradient.addColorStop(0.4, getTemperatureColorRGBA(safeTemp, 0.35));
    glowGradient.addColorStop(1, getTemperatureColorRGBA(safeTemp, 0.05));

    ctx.fillStyle = glowGradient;
    ctx.beginPath();
    ctx.arc(x, y, glowRadius, 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.arc(x, y, Math.max(1, 14), 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = '#ffffff';
    ctx.beginPath();
    ctx.arc(x, y, Math.max(1, 8), 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = color;
    ctx.beginPath();
    ctx.arc(x, y, Math.max(1, 5), 0, Math.PI * 2);
    ctx.fill();

    ctx.fillStyle = '#ffffff';
    ctx.font = 'bold 11px Arial';
    ctx.textAlign = 'center';
    ctx.shadowColor = 'rgba(0,0,0,0.9)';
    ctx.shadowBlur = 4;
    ctx.fillText(`${safeTemp.toFixed(0)}°C`, x, y - 25);
    ctx.shadowBlur = 0;
  });

  ctx.restore();
}

function drawLabels(ctx, x, y, w, h) {
  ctx.save();

  ctx.fillStyle = '#ffd700';
  ctx.font = 'bold 14px Arial';
  ctx.textAlign = 'center';

  ctx.fillText('集烟盅', x + w / 2, y - 25);

  ctx.fillStyle = '#8892b0';
  ctx.font = '12px Arial';
  ctx.fillText('烟气上升 →', x + w + 30, y + h / 2);

  ctx.fillText('↑ 松烟收集区', x + w / 2, y + 30);
  ctx.fillText('↓ 松枝燃烧区', x + w / 2, y + h - 10);

  ctx.restore();
}

export default StoveCanvas;
