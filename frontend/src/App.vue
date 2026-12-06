<script setup lang="ts">
// 第一阶段：项目骨架占位页。后续阶段将在此挂载完整应用界面。
</script>

<template>
  <main class="splash">
    <div class="logo">
      <span class="ssh">ssh</span><span class="go">GO</span>
    </div>
    <p class="tagline">免费开源的 Windows SSH 管理与运维面板</p>
    <div class="version">项目骨架已就绪</div>
  </main>
</template>

<style>
:root {
  color-scheme: dark;
  font-family: "Segoe UI", "Microsoft YaHei", system-ui, sans-serif;
}

* {
  box-sizing: border-box;
  margin: 0;
  padding: 0;
}

html,
body,
#app {
  height: 100%;
  width: 100%;
}

body {
  background: radial-gradient(circle at 30% 20%, #1b2333 0%, #11141c 55%, #0b0d13 100%);
  color: #e6eaf2;
  overflow: hidden;
}

.splash {
  height: 100%;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 14px;
  user-select: none;
}

.logo {
  font-size: 64px;
  font-weight: 800;
  letter-spacing: 2px;
  line-height: 1;
}

.logo .ssh {
  color: #e6eaf2;
}

.logo .go {
  background: linear-gradient(135deg, #4f8cff, #22d3ee);
  -webkit-background-clip: text;
  background-clip: text;
  color: transparent;
}

.tagline {
  font-size: 15px;
  color: #8b95a8;
}

.version {
  margin-top: 8px;
  font-size: 12px;
  color: #4f5a70;
}
</style>
