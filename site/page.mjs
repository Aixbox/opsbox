const icon = name => `<svg class="icon" aria-hidden="true"><use href="./assets/icons.svg#${name}"/></svg>`;
const brand = `<a class="brand" href="#top"><img width="38" height="38" alt="" src="./assets/mark.svg">opsbox</a>`;

export function render({ lang, version, downloads, repo }) {
  const en = lang === 'en';
  const t = (cn, english) => en ? english : cn;
  const github = `https://github.com/${repo}`;
  const url = 'https://aixbox.github.io/opsbox/';
  const guide = `${github}/blob/main/docs/cli.md`;
  const title = t('opsbox — AI Agent 的本地运维闸门', 'opsbox — Local ops control for AI agents');
  const intro = t('让 AI Agent 通过 CLI 操作服务器、数据库和 Redis。凭证留在本机，关键操作由你审批，每一步都有记录。',
    'Give agents CLI access to servers, databases and Redis. Keep credentials on your machine, approve sensitive changes and review every action.');
  const nav = [
    ['demo', t('交互演示', 'Playground')], ['features', t('工作原理', 'How it works')],
    ['start', t('快速上手', 'Quick start')], ['faq', t('常见问题', 'FAQ')],
  ];
  const cta = `<a class="button primary" href="#download">${icon('download')}${t('下载 opsbox', 'Get opsbox')}</a>`;
  const platforms = [
    ['square-terminal', 'SSH'], ['mysql', 'MySQL'], ['postgresql', 'PostgreSQL'],
    ['redis', 'Redis'], ['valkey', 'Valkey'],
  ];
  const examples = [
    {
      type: 'SSH', symbol: 'terminal', target: 'web-prod', cli: 'sshctl exec',
      command: 'sudo systemctl restart nginx', result: 'exit 0 · 328 ms',
      label: t('重启 Web 服务', 'Restart a web service'),
      description: t('这台服务器开启了逐条审批。重启 Nginx 前，先核对目标和完整命令。', 'This server requires approval for each command. Check the host and command before restarting Nginx.'),
    }, {
      type: 'SQL', symbol: 'database', target: 'shop-db', cli: 'sqlctl query',
      command: "UPDATE items SET stock = 20 WHERE id = 42", result: '1 row · 24 ms',
      label: t('更新商品库存', 'Update inventory'),
      description: t('这条连接只对写操作要求审批。查询可直接执行，修改库存要等你确认。', 'Reads can run directly on this connection. Changing a stock count requires approval.'),
    }, {
      type: 'Redis', symbol: 'layers', target: 'cache-prod', cli: 'redisctl exec',
      command: 'EXPIRE product:42 600', result: '(integer) 1 · 6 ms',
      label: t('设置缓存过期时间', 'Set a cache expiry'),
      description: t('将商品缓存的有效期设为 10 分钟。写命令审批已开启，你可以拒绝这次修改。', 'The agent wants to expire a cache key in ten minutes. You can decline this write request.'),
    },
  ];
  const features = [
    ['lock-keyhole', t('凭证留在本机', 'Local credentials'),
      t('把连接保存在桌面端。密码和私钥用 AES-256-GCM 加密，Agent 只需指定连接名。', 'Save connections in the desktop app. AES-256-GCM protects passwords and keys at rest. Agents use connection names.')],
    ['shield-check', t('按连接决定权限', 'Per-connection rules'),
      t('先检查拦截规则，再按连接策略放行或送审。你在桌面端处理请求，CLI 无法自行批准。', 'Block rules run first. The connection policy decides what needs review. Only you can approve in the desktop app.')],
    ['file-clock', t('执行记录可追溯', 'An audit trail'),
      t('在执行日志里查看命令、状态和耗时。输出加密保存，保留天数由你设置。', 'Review commands, status and duration in the execution log. Output is encrypted at rest and you control retention.')],
  ];
  const steps = [
    [t('添加连接', 'Add a connection'), t('启动 opsbox，在「连接」页添加服务器、数据库或 Redis，选择启用状态和审批策略。', 'Start opsbox, add a server, database or Redis connection and choose its approval policy.')],
    [t('一键安装 CLI', 'Install the CLIs'), t('在右上角打开「AI CLI」，点击「一键安装」。重开终端后即可使用 sshctl、sqlctl 和 redisctl。', 'Open AI CLI in the top right and select Install. Reopen the terminal to use sshctl, sqlctl and redisctl.')],
    [t('把提示词交给 Agent', 'Share the prompt'), t('点击连接页底部的「复制给 AI Agent 的提示词」，粘贴到对话中。之后在「待批准」面板处理请求。', 'Copy the agent prompt from the bottom of the connection page and paste it into your conversation. Review requests in Pending approvals.')],
  ];
  const faq = [
    [t('需要额外部署服务吗？', 'Do I need to deploy a server?'), t('不需要。opsbox 在 Windows 或 macOS 上本地运行，连接、设置和审计日志都保存在这台电脑上。它面向本机单用户使用。', 'No. The desktop app runs on Windows or macOS and stores connections, settings and logs on your computer. It is designed for a single local user.')],
    [t('哪些 AI Agent 可以接入？', 'Which AI agents work with opsbox?'), t('能调用本机命令行的 Agent 都可以使用，例如 Claude Code、Codex 和 OpenCode。安装内置 CLI 后，把连接页的提示词发给 Agent 即可。', 'Agents with access to your local shell, such as Claude Code, Codex and OpenCode, can use the bundled CLIs. Install them and share the prompt from the connection page.')],
    [t('所有命令都需要我批准吗？', 'Does every command require approval?'), t('取决于连接策略。SSH 可选审计放行或逐条审批；SQL 和 Redis 可选只读、写操作审批或放行。命中禁止规则的操作会被拦截。', 'It depends on the connection. SSH supports audit or per-command approval. SQL and Redis support read-only, write approval or allow modes. Blocked operations are stopped.')],
    [t('如何暂停 Agent 对某个连接的访问？', 'How do I pause access?'), t('在「连接」页停用对应连接，并结束该连接下的活动会话。需要恢复访问时，再重新启用连接。', 'Disable the connection on the Connections page and close its active sessions. Re-enable the connection when you want to restore access.')],
    [t('支持哪些数据库和缓存？', 'Which databases and caches are supported?'), t('SQL 支持 MySQL 与 PostgreSQL。Redis 模块支持单机 Redis 与 Valkey，暂不支持集群和哨兵。', 'SQL supports MySQL and PostgreSQL. The Redis module works with standalone Redis and Valkey instances. Clusters and Sentinel are not supported yet.')],
  ];

  return `<!doctype html>
<html lang="${lang}" id="top">
<head>
  <meta charset="utf-8">
  <meta name="viewport" content="width=device-width,initial-scale=1">
  <title>${title}</title>
  <meta name="description" content="${intro}">
  <meta name="theme-color" content="#f9fcfb">
  <meta property="og:title" content="${title}">
  <meta property="og:description" content="${intro}">
  <meta property="og:image" content="${url}assets/share.jpg">
  <meta property="og:url" content="${url}${en ? 'en.html' : ''}">
  <meta property="og:type" content="website">
  <link rel="canonical" href="${url}${en ? 'en.html' : ''}">
  <link rel="alternate" hreflang="zh-CN" href="${url}">
  <link rel="alternate" hreflang="en" href="${url}en.html">
  <link rel="icon" href="./assets/mark.svg">
  <link rel="preload" as="font" type="font/woff2" href="./assets/manrope.woff2" crossorigin>
  <link rel="stylesheet" href="./style.css">
  <script src="./app.js" defer></script>
</head>
<body>
<a href="#main" class="skip">${t('跳至正文', 'Skip to main content')}</a>
<header>
  <div class="wrap bar">
    ${brand}
    <nav id="nav" aria-label="${t('主导航', 'Main menu')}">
      ${nav.map(([id, label]) => `<a href="#${id}">${label}</a>`).join('')}
    </nav>
    <div class="tools">
      <a class="locale" href="${t('./en.html','./')}" lang="${t('en','zh-CN')}" aria-label="${t('English','简体中文')}">${icon('languages')}${t('EN', '中文')}</a>
      <a class="github" href="${github}">${icon('github')}GitHub${icon('arrow-up-right')}</a>
      <button id="menu" aria-label="${t('菜单', 'Menu')}" aria-expanded="false" aria-controls="nav">${icon('menu')}${icon('x')}</button>
    </div>
  </div>
</header>
<main id="main">
  <div class="stage">
    <div class="hero wrap">
      <div class="pitch">
        <a class="version" href="${github}/releases/tag/${version}"><i></i>${version} ${t('现已发布','is out')}${icon('chevron-right')}</a>
        <h1>${t('AI Agent 的<br>本地运维闸门','Local ops for<br>AI agents')}<span class="caret" aria-hidden="true"></span></h1>
        <p>${en ? intro : intro.replace('。凭证', '。<br>凭证')}</p>
        <div class="actions">
          ${cta}
          <a class="button movie" href="./assets/sshctl.mp4">${icon('circle-play')}${t('观看宣传片','Watch video')}</a>
        </div>
        <div class="system">${icon('windows')}Windows <i></i> ${icon('apple')}macOS <i></i> ${t('MIT 开源', 'MIT License')}</div>
      </div>
      <div class="machine" aria-hidden="true">
        <div class="assembly">
          <img class="base" width="2048" height="1632" src="./assets/base.webp" alt="" fetchpriority="high">
          <div class="lid"><img width="2048" height="1632" src="./assets/gate.webp" alt="" fetchpriority="high"></div>
          <svg class="paths" viewBox="0 0 960 765" fill="none">
            <path d="M-60 653 184 552H269L339 534"/>
            <path d="M92 674 185 638H278L381 600"/>
            <path d="M390 690 454 666V651L514 628"/>
            <path d="M648 603 720 633H808L963 694"/>
            <path d="M749 547 803 559H847L961 509"/>
            <path d="M748 492 822 461H902L969 434"/>
          </svg>
          <span class="diodes"></span>
        </div>
      </div>
      <button class="motion" aria-label="${t('动画效果','Motion')}" aria-pressed="true">${icon('pause')}${icon('play')}</button>
    </div>
  </div>
  <div class="wrap compatibility">
    <span>${t('支持连接', 'Works with')}</span>
    <ul>${platforms.map(([glyph, label]) => `<li>${icon(glyph)}${label}</li>`).join('')}</ul>
  </div>
  <section class="wrap section" id="demo">
    <div class="section-title">
      <h2>${t('这条命令，放行吗？','Would you approve this?')}</h2>
      <p>${t('选择一个场景，试试在 opsbox 里审批 Agent 的请求。', 'Pick a scenario and review a request from your agent.')}</p>
    </div>
    <div class="playground">
      <div class="choices" role="group" aria-label="${t('演示场景','Choose a scenario')}">
        ${examples.map(({type, symbol, label, description, target, command, cli, result}, i) => `
        <button aria-pressed="${i === 0}" data-target="${target}" data-command="${command}" data-cli="${cli}" data-output="${result}">
          ${icon(symbol)}<span>${type}<b>${label}</b></span>${icon('chevron-right')}
          <span class="detail">${description}</span>
        </button>`).join('')}
      </div>
      <p class="mobile-detail"></p>
      <div class="console" data-state="pending">
        <div class="shell">
          <div class="shell-bar"><i></i><span>Agent CLI</span><small>${t('模拟演示', 'Simulation')}</small></div>
          <div class="cmd"><b>$</b> <code id="request"></code><span class="cursor"></span></div>
          <div class="reply" aria-live="polite"></div>
        </div>
        <div class="review">
          <div class="review-head"><img src="./assets/mark.svg" width="26" height="26" alt="">opsbox<span id="status"></span></div>
          <div class="review-row"><span>${t('目标连接','Connection')}</span><code id="host"></code></div>
          <div class="review-row"><span>${t('操作内容','Command')}</span><code id="operation"></code></div>
          <div class="decision">
            <button class="button" id="reject">${icon('x')}${t('拒绝','Reject')}</button>
            <button class="button primary" id="approve">${icon('check')}${t('批准执行','Approve')}</button>
            <button class="button" id="reset" hidden>${icon('rotate-ccw')}${t('重新演示','Try again')}</button>
          </div>
        </div>
      </div>
    </div>
  </section>
  <section class="principles" id="features">
    <div class="wrap section">
      <h2>${t('在 Agent 和服务器之间','Between your agent and your servers')}</h2>
      <div class="flow" aria-hidden="true">
        <span>${icon('bot')} AI Agent</span><i></i>
        <span><img width="40" height="40" src="./assets/mark.svg" alt="">opsbox</span><i></i>
        <span>${icon('server')}${t('服务器', 'Server')}</span>
      </div>
      <div class="feature-list">
        ${features.map(([glyph, heading, text]) => `<article>${icon(glyph)}<h3>${heading}</h3><p>${text}</p></article>`).join('')}
      </div>
    </div>
  </section>
  <section class="wrap section split" id="start">
    <div>
      <h2>${t('接入你的 Agent', 'Connect your agent')}</h2>
      <a class="more" href="${guide}">${icon('book-open')}${t('CLI 使用指南','CLI guide (中文)')}${icon('arrow-up-right')}</a>
    </div>
    <ol>
      ${steps.map(([heading, text]) => `<li><h3>${heading}</h3><p>${text}</p></li>`).join('')}
    </ol>
  </section>
  <section class="wrap section split" id="faq">
    <div>
      <h2>${t('常见问题','FAQ')}</h2>
      <a class="more" href="${github}/issues">${t('在 GitHub 提问','Ask on GitHub')}${icon('arrow-up-right')}</a>
    </div>
    <div>${faq.map(([q, a]) => `<details><summary>${q}${icon('plus')}</summary><p>${a}</p></details>`).join('')}</div>
  </section>
  <section class="downloads" id="download">
    <div class="wrap section">
      <h2>${t('下载 opsbox','Get opsbox')}</h2>
      <a class="more" href="${github}/releases/tag/${version}">${version} ${t('更新日志','Release notes')}${icon('arrow-up-right')}</a>
      <div class="packages">
        ${[['windows','Windows','windows','winZip','EXE'],['apple','macOS','macos','macZip','DMG']].map(([glyph, os, installer, portable, format]) => `
        <article>
          <h3>${icon(glyph)}${os}</h3>
          <p>${os === 'macOS' ? 'Apple Silicon / Intel' : 'Windows x64'}</p>
          <a class="button primary" href="${downloads[installer].url}">${icon('download')}${t('安装版','Installer')} ${format}<span>${downloads[installer].size}</span></a>
          <a href="${downloads[portable].url}">${icon('package')}${t('免安装版','Portable')} ZIP · ${downloads[portable].size}</a>
        </article>`).join('')}
      </div>
      <p>${t('当前版本未做代码签名，首次打开时系统可能会提示。','This release is unsigned. Your system may show a notice on first launch.')} <a href="${github}/${t('#下载安装','blob/main/README.en.md#download')}">${t('安装说明','Install notes')}</a></p>
    </div>
  </section>
</main>
<footer class="wrap">
  ${brand}<span>© 2026 Aixbox</span>
  <a href="${github}/blob/main/LICENSE">MIT</a><a href="${github}">GitHub</a><a href="${github}/releases">Releases</a>
  <a href="#top" aria-label="${t('回到顶部','Back to top')}">${icon('arrow-up')}</a>
</footer>
<dialog aria-labelledby="movie-title">
  <div><strong id="movie-title">${t('都用上 AI 编程了，你还在手动 SSH 运维？','Still managing SSH by hand?')}</strong><button aria-label="${t('关闭','Close')}">${icon('x')}</button></div>
  <video controls playsinline preload="none" data-poster="./assets/sshctl.jpg" aria-label="${t('用 sshctl 查询测试机的剩余磁盘空间','Check free disk space with sshctl')}">
    <track kind="subtitles" src="./assets/sshctl.zh.vtt" srclang="zh-CN" label="简体中文">
    <track kind="subtitles" src="./assets/sshctl.en.vtt" srclang="en" label="English"${en ? ' default' : ''}>
  </video>
</dialog>
</body>
</html>`;
}
