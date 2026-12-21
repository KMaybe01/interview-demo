import { motion, type Variants } from 'motion/react';
import { Link } from 'react-router';
import HeroCanvas from './HeroCanvas';

const reduceMotion =
  typeof window !== 'undefined' &&
  typeof window.matchMedia === 'function' &&
  window.matchMedia('(prefers-reduced-motion: reduce)').matches;

const rise: Variants = {
  hidden: { opacity: 0, y: 24 },
  visible: { opacity: 1, y: 0, transition: { duration: 0.55, ease: 'easeOut' } },
};

const features = [
  {
    stage: '01',
    icon: 'book',
    title: '基础夯实',
    details: 'HTML5 · CSS3 · JavaScript 核心 · Web API · 20+ 手写实现',
    count: '14 篇文档',
    accent: '#3eaf7c',
    link: '/S1-基础夯实/',
  },
  {
    stage: '02',
    icon: 'layers',
    title: '框架深入',
    details: 'Vue3 · React19 · Angular22 · 框架对比与选型',
    count: '7 篇文档',
    accent: '#2196f3',
    link: '/S2-框架深入/',
  },
  {
    stage: '03',
    icon: 'trend',
    title: '进阶提升',
    details: '浏览器原理 · 性能优化 · 工程化 · 监控埋点 · Node.js',
    count: '8 篇文档',
    accent: '#f59e0b',
    link: '/S3-进阶提升/',
  },
  {
    stage: '04',
    icon: 'code',
    title: 'Go 语言',
    details: 'Go 基础 · 并发编程 · Web 开发 · 微服务架构',
    count: '49 篇文档',
    accent: '#00add8',
    link: '/S6-Go/',
  },
  {
    stage: '05',
    icon: 'sparkles',
    title: 'AI 前沿',
    details:
      '六关卡从 0 到 1：流式对话 · RAG · Agent 与工具 · 企业级工程化 · MCP 2026-07-28 / A2A v1.0 · 前端 AI 交互层',
    count: '74 篇文档',
    accent: '#8b5cf6',
    link: '/S5-AI/',
  },
  {
    stage: '06',
    icon: 'target',
    title: '面试冲刺',
    details: '简历优化 · 项目复盘 · 反向面试 · 真实项目深度分析',
    count: '21 篇文档',
    accent: '#ef4444',
    link: '/S4-面试冲刺/',
  },
];

const iconPaths: Record<string, React.ReactNode> = {
  book: (
    <>
      <path d="M4 19.5A2.5 2.5 0 0 1 6.5 17H20" />
      <path d="M6.5 2H20v20H6.5A2.5 2.5 0 0 1 4 19.5v-15A2.5 2.5 0 0 1 6.5 2Z" />
    </>
  ),
  layers: (
    <>
      <path d="m12 2 9 5-9 5-9-5 9-5Z" />
      <path d="m3 12 9 5 9-5" />
      <path d="m3 17 9 5 9-5" />
    </>
  ),
  trend: (
    <>
      <path d="m3 17 6-6 4 4 8-8" />
      <path d="M15 7h6v6" />
    </>
  ),
  code: (
    <>
      <path d="m8 8-4 4 4 4" />
      <path d="m16 8 4 4-4 4" />
    </>
  ),
  sparkles: (
    <>
      <path d="M12 3l1.9 5.1L19 10l-5.1 1.9L12 17l-1.9-5.1L5 10l5.1-1.9L12 3Z" />
      <path d="M19 16l.7 1.8 1.8.7-1.8.7L19 21l-.7-1.8-1.8-.7 1.8-.7L19 16Z" />
    </>
  ),
  target: (
    <>
      <circle cx="12" cy="12" r="9" />
      <circle cx="12" cy="12" r="5" />
      <circle cx="12" cy="12" r="1" />
    </>
  ),
};

function CardIcon({ name }: { name: string }) {
  return (
    <svg
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      {iconPaths[name]}
    </svg>
  );
}

function FeatureCard({ f, i }: { f: (typeof features)[number]; i: number }) {
  return (
    <motion.div
      initial={reduceMotion ? { opacity: 1 } : { opacity: 0, y: 30 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, amount: 0.2 }}
      transition={{
        duration: reduceMotion ? 0 : 0.45,
        delay: reduceMotion ? 0 : i * 0.08,
        ease: 'easeOut',
      }}
    >
      <Link
        to={f.link}
        className="feature-card"
        style={{ '--card-accent': f.accent } as React.CSSProperties}
      >
        <span className="feature-stage" aria-hidden="true">
          {f.stage}
        </span>
        <span className="feature-icon">
          <CardIcon name={f.icon} />
        </span>
        <div className="feature-body">
          <span className="feature-kicker" aria-hidden="true">
            STAGE {f.stage}
          </span>
          <strong className="feature-title">{f.title}</strong>
          <p className="feature-details">{f.details}</p>
          <div className="feature-meta">
            <span>{f.count}</span>
            <span className="feature-arrow" aria-hidden="true">
              →
            </span>
          </div>
        </div>
      </Link>
    </motion.div>
  );
}

function MottoCard({ children, delay }: { children: React.ReactNode; delay: number }) {
  return (
    <motion.div
      initial={reduceMotion ? { opacity: 1 } : { opacity: 0, y: 24 }}
      whileInView={{ opacity: 1, y: 0 }}
      viewport={{ once: true, amount: 0.2 }}
      transition={{
        duration: reduceMotion ? 0 : 0.4,
        delay: reduceMotion ? 0 : delay,
        ease: 'easeOut',
      }}
    >
      {children}
    </motion.div>
  );
}

export default function HomePage() {
  return (
    <motion.div
      className="home"
      initial={reduceMotion ? false : { opacity: 0 }}
      animate={{ opacity: 1 }}
      transition={{ duration: 0.4 }}
    >
      <section className="hero">
        <HeroCanvas />
        <div className="hero-bg" />
        <motion.div
          className="hero-content"
          initial={reduceMotion ? false : 'hidden'}
          animate="visible"
          variants={{
            visible: {
              transition: {
                staggerChildren: reduceMotion ? 0 : 0.12,
                delayChildren: reduceMotion ? 0 : 0.08,
              },
            },
          }}
        >
          <motion.div className="hero-eyebrow" variants={rise}>
            <span className="hero-eyebrow-dot" aria-hidden="true" />
            FRONTEND KNOWLEDGE BASE
          </motion.div>
          <motion.h1 className="hero-title" variants={rise}>
            前端知识体系
          </motion.h1>
          <motion.p className="hero-tagline" variants={rise}>
            从基础到 AI 前沿，一份持续更新的前端知识地图！
          </motion.p>
          <motion.div className="hero-actions" variants={rise}>
            <Link to="/S1-基础夯实/" className="hero-btn hero-btn-primary">
              开始学习
            </Link>
            <a
              href={`${import.meta.env.BASE_URL}resume.html`}
              target="_blank"
              rel="noopener noreferrer"
              className="hero-btn hero-btn-secondary"
            >
              <svg
                className="hero-btn-icon"
                viewBox="0 0 24 24"
                fill="none"
                stroke="currentColor"
                strokeWidth="1.8"
                strokeLinecap="round"
                strokeLinejoin="round"
                aria-hidden="true"
              >
                <path d="M12 20h9" />
                <path d="M16.5 3.5a2.12 2.12 0 0 1 3 3L7 19l-4 1 1-4Z" />
              </svg>
              简历编辑
            </a>
          </motion.div>
        </motion.div>
      </section>

      <section className="features">
        <div className="features-grid">
          {features.map((f, i) => (
            <FeatureCard key={f.link} f={f} i={i} />
          ))}
        </div>
      </section>

      <section className="home-motto">
        <motion.blockquote
          initial={reduceMotion ? { opacity: 1 } : { opacity: 0, x: -20 }}
          whileInView={{ opacity: 1, x: 0 }}
          viewport={{ once: true, amount: 0.2 }}
          transition={{ duration: reduceMotion ? 0 : 0.4, ease: 'easeOut' }}
        >
          <strong>最佳跳槽时机 = 你不需要跳槽的时候</strong>
        </motion.blockquote>
        <div className="motto-cards">
          <MottoCard delay={0.1}>
            <div className="motto-card">
              <span className="motto-icon">🔋</span>
              <div className="motto-body">
                <strong>保持可被雇佣</strong>
                <p>每季度更新一次简历，让市场随时为你定价</p>
              </div>
            </div>
          </MottoCard>
          <MottoCard delay={0.2}>
            <div className="motto-card">
              <span className="motto-icon">🎯</span>
              <div className="motto-body">
                <strong>离职者心态打工</strong>
                <p>今天做的事，能写进下一份简历吗？</p>
              </div>
            </div>
          </MottoCard>
          <MottoCard delay={0.3}>
            <div className="motto-card">
              <span className="motto-icon">🛤️</span>
              <div className="motto-body">
                <strong>入职第一天就布局未来</strong>
                <p>积累「资本」而非「年谈资」，别让自己无处可去</p>
              </div>
            </div>
          </MottoCard>
        </div>
      </section>
    </motion.div>
  );
}
