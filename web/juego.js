export function createBrickGame(canvas, updateHUD) {
  const drawing = canvas.getContext("2d");
  const width = canvas.width;
  const height = canvas.height;
  const paddleWidth = 123;
  const paddleY = height - 25;
  const radius = 7;
  const keys = new Set();
  let active = false;
  let frame = 0;
  let previousTime = null;
  let paddle = (width - paddleWidth) / 2;
  let score = 0;
  let level = 1;
  let blocks;
  let ball;

  function resetBall() {
    const direction = level % 2 === 0 ? -1 : 1;
    ball = { x: paddle + paddleWidth / 2, y: paddleY - 19, vx: direction * 145, vy: -247, delay: 0.65 };
  }

  function buildBoard() {
    const tones = ["#9dabff", "#72ddc4", "#e7bb67", "#fa86a7"];
    blocks = [];
    for (let row = 0; row < tones.length; row++) {
      const count = row % 2 ? 8 : 9;
      const gap = 13;
      const blockWidth = (width - 100 - 8 * gap) / 9;
      const left = (width - count * blockWidth - (count - 1) * gap) / 2;
      for (let col = 0; col < count; col++) {
        blocks.push({ x: left + col * (blockWidth + gap), y: 31 + row * 28, width: blockWidth, height: 16,
          color: tones[(row + level - 1) % tones.length], visible: true });
      }
    }
  }

  function box(x, y, w, h, color) {
    drawing.fillStyle = color;
    drawing.beginPath();
    drawing.roundRect(x, y, w, h, 4);
    drawing.fill();
  }

  function draw() {
    drawing.clearRect(0, 0, width, height);
    for (const block of blocks) {
      if (block.visible) box(block.x, block.y, block.width, block.height, block.color);
    }
    box(paddle, paddleY, paddleWidth, 11, "#f5f8ee");
    drawing.fillStyle = "#ffb0ca";
    drawing.beginPath();
    drawing.arc(ball.x, ball.y, radius, 0, Math.PI * 2);
    drawing.fill();
  }

  function movePaddle(x) {
    paddle = Math.max(0, Math.min(width - paddleWidth, x));
    if (ball.delay > 0) ball.x = paddle + paddleWidth / 2;
  }

  function move(seconds) {
    const direction = Number(keys.has("ArrowRight")) - Number(keys.has("ArrowLeft"));
    if (direction) movePaddle(paddle + direction * 440 * seconds);
    if (ball.delay > 0) {
      ball.delay -= seconds;
      return;
    }
    const beforeX = ball.x;
    const beforeY = ball.y;
    ball.x += ball.vx * seconds;
    ball.y += ball.vy * seconds;
    if (ball.x < radius || ball.x > width - radius) {
      ball.vx *= -1;
      ball.x = Math.max(radius, Math.min(width - radius, ball.x));
    }
    if (ball.y < radius) {
      ball.y = radius;
      ball.vy = Math.abs(ball.vy);
    }
    for (const block of blocks) {
      if (!block.visible || ball.x + radius <= block.x || ball.x - radius >= block.x + block.width ||
          ball.y + radius <= block.y || ball.y - radius >= block.y + block.height) continue;
      if (beforeX + radius <= block.x || beforeX - radius >= block.x + block.width) ball.vx *= -1;
      else ball.vy *= -1;
      ball.x = beforeX;
      ball.y = beforeY;
      block.visible = false;
      score += 10;
      if (blocks.every((item) => !item.visible)) {
        level++;
        buildBoard();
        resetBall();
      }
      updateHUD(score, level);
      break;
    }
    if (ball.vy > 0 && beforeY + radius <= paddleY && ball.y + radius >= paddleY &&
        ball.x >= paddle - radius && ball.x <= paddle + paddleWidth + radius) {
      const relative = (ball.x - paddle - paddleWidth / 2) / (paddleWidth / 2);
      const angle = Math.max(-1, Math.min(1, relative)) * 1.0;
      const speed = 282 + Math.min(level, 7) * 15;
      ball.vx = Math.sin(angle) * speed;
      ball.vy = -Math.cos(angle) * speed;
      ball.y = paddleY - radius;
    }
    if (ball.y - radius > height) resetBall();
  }

  function tick(time) {
    const seconds = previousTime === null ? 0 : Math.min((time - previousTime) / 1000, 0.025);
    previousTime = time;
    move(seconds);
    draw();
    frame = requestAnimationFrame(tick);
  }

  function setActive(next) {
    if (active === next) return;
    active = next;
    previousTime = null;
    if (next) {
      frame = requestAnimationFrame(tick);
    } else {
      cancelAnimationFrame(frame);
      keys.clear();
    }
  }

  function reset() {
    score = 0;
    level = 1;
    paddle = (width - paddleWidth) / 2;
    buildBoard();
    resetBall();
    draw();
    updateHUD(score, level);
  }

  function pointer(event) {
    if (!active || (event.type === "pointermove" && event.pointerType !== "mouse" && !canvas.hasPointerCapture(event.pointerId))) return;
    const bounds = canvas.getBoundingClientRect();
    movePaddle((event.clientX - bounds.left) * width / bounds.width - paddleWidth / 2);
  }

  canvas.addEventListener("pointerdown", (event) => {
    canvas.focus({ preventScroll: true });
    canvas.setPointerCapture(event.pointerId);
    pointer(event);
  });
  canvas.addEventListener("pointermove", pointer);
  canvas.addEventListener("keydown", (event) => {
    if (!active || (event.key !== "ArrowLeft" && event.key !== "ArrowRight")) return;
    keys.add(event.key);
    event.preventDefault();
  });
  canvas.addEventListener("keyup", (event) => keys.delete(event.key));
  canvas.addEventListener("blur", () => keys.clear());
  reset();
  return { setActive, reset };
}
