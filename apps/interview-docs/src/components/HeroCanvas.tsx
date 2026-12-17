import { useEffect, useRef } from 'react';

type Particle = {
  x: number;
  y: number;
  vx: number;
  vy: number;
  r: number;
  glow: number;
};

export default function HeroCanvas() {
  const canvasRef = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    const canvas = canvasRef.current;
    if (!canvas) return;
    const ctx = canvas.getContext('2d');
    if (!ctx) return;

    const host = canvas.parentElement;
    const reduceMotion =
      typeof window.matchMedia === 'function' &&
      window.matchMedia('(prefers-reduced-motion: reduce)').matches;

    const count = 50;
    const maxDist = 150;
    const maxDistSq = maxDist * maxDist;
    const particles: Particle[] = [];
    const mouse = { x: 0, y: 0, active: false };

    let animId = 0;
    let running = false;
    let onScreen = true;
    let w = 0;
    let h = 0;
    let brand = '#3eaf7c';
    let blue = '#2196f3';
    let io: IntersectionObserver | null = null;

    const readColors = () => {
      const style = getComputedStyle(document.documentElement);
      brand = style.getPropertyValue('--c-brand').trim() || '#3eaf7c';
      blue = style.getPropertyValue('--c-brand-blue').trim() || '#2196f3';
    };

    const resize = () => {
      w = canvas.clientWidth;
      h = canvas.clientHeight;
      const dpr = Math.min(window.devicePixelRatio || 1, 2);
      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(h * dpr);
      ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
      for (const p of particles) {
        if (p.x > w) p.x = Math.random() * w;
        if (p.y > h) p.y = Math.random() * h;
      }
    };

    const init = () => {
      readColors();
      resize();
      for (let i = 0; i < count; i++) {
        particles.push({
          x: Math.random() * w,
          y: Math.random() * h,
          vx: (Math.random() - 0.5) * 0.5,
          vy: (Math.random() - 0.5) * 0.5,
          r: Math.random() * 2 + 1,
          glow: 0,
        });
      }
    };

    const draw = () => {
      ctx.clearRect(0, 0, w, h);

      for (let i = 0; i < particles.length; i++) {
        const p = particles[i];

        if (mouse.active) {
          const mdx = mouse.x - p.x;
          const mdy = mouse.y - p.y;
          const md = Math.sqrt(mdx * mdx + mdy * mdy) || 1;
          p.glow = md < 180 ? 1 - md / 180 : 0;
          if (md < 180) {
            p.vx += (mdx / md) * 0.008;
            p.vy += (mdy / md) * 0.008;
          }
        } else {
          p.glow = 0;
        }

        const speed = Math.sqrt(p.vx * p.vx + p.vy * p.vy) || 1;
        if (speed > 0.9) {
          p.vx = (p.vx / speed) * 0.9;
          p.vy = (p.vy / speed) * 0.9;
        }

        p.x += p.vx;
        p.y += p.vy;
        if (p.x < 0 || p.x > w) p.vx *= -1;
        if (p.y < 0 || p.y > h) p.vy *= -1;

        ctx.beginPath();
        ctx.arc(p.x, p.y, p.r + p.glow * 0.8, 0, Math.PI * 2);
        ctx.fillStyle = brand;
        ctx.globalAlpha = 0.4 + p.glow * 0.5;
        ctx.fill();

        for (let j = i + 1; j < particles.length; j++) {
          const q = particles[j];
          const dx = p.x - q.x;
          const dy = p.y - q.y;
          const distSq = dx * dx + dy * dy;
          if (distSq < maxDistSq) {
            const dist = Math.sqrt(distSq);
            const glow = Math.max(p.glow, q.glow);
            ctx.beginPath();
            ctx.moveTo(p.x, p.y);
            ctx.lineTo(q.x, q.y);
            ctx.strokeStyle = blue;
            ctx.globalAlpha = 0.12 * (1 - dist / maxDist) + glow * 0.18;
            ctx.lineWidth = 1;
            ctx.stroke();
          }
        }
      }
      ctx.globalAlpha = 1;
    };

    const tick = () => {
      draw();
      animId = requestAnimationFrame(tick);
    };

    const start = () => {
      if (running) return;
      running = true;
      animId = requestAnimationFrame(tick);
    };

    const stop = () => {
      running = false;
      cancelAnimationFrame(animId);
    };

    const onPointerMove = (e: PointerEvent) => {
      const rect = canvas.getBoundingClientRect();
      mouse.x = e.clientX - rect.left;
      mouse.y = e.clientY - rect.top;
      mouse.active = true;
    };

    const onPointerLeave = () => {
      mouse.active = false;
    };

    const onVisibility = () => {
      if (document.hidden) stop();
      else if (onScreen && !reduceMotion) start();
    };

    const themeObserver = new MutationObserver(readColors);
    themeObserver.observe(document.documentElement, {
      attributes: true,
      attributeFilter: ['class'],
    });

    init();

    if (reduceMotion) {
      draw();
    } else if ('IntersectionObserver' in window) {
      io = new IntersectionObserver(([entry]) => {
        onScreen = entry.isIntersecting;
        if (onScreen && !document.hidden) start();
        else stop();
      });
      io.observe(canvas);
    } else {
      start();
    }

    window.addEventListener('resize', resize);
    document.addEventListener('visibilitychange', onVisibility);
    host?.addEventListener('pointermove', onPointerMove);
    host?.addEventListener('pointerleave', onPointerLeave);

    return () => {
      stop();
      themeObserver.disconnect();
      io?.disconnect();
      window.removeEventListener('resize', resize);
      document.removeEventListener('visibilitychange', onVisibility);
      host?.removeEventListener('pointermove', onPointerMove);
      host?.removeEventListener('pointerleave', onPointerLeave);
    };
  }, []);

  return <canvas ref={canvasRef} className="hero-canvas" />;
}
