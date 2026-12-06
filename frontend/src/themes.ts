import { reactive } from 'vue'

export interface TerminalPalette {
  background: string
  foreground: string
  cursor: string
  selectionBackground: string
  black: string
  red: string
  green: string
  yellow: string
  blue: string
  magenta: string
  cyan: string
  white: string
  brightBlack: string
}

export interface ThemePreset {
  key: string
  name: string
  dark: boolean
  wallpaper: string
  vars: Record<string, string>
  terminal: TerminalPalette
}

const STORAGE_KEY = 'sshgo-theme'

export const themes: ThemePreset[] = [
  {
    key: 'deep-space',
    name: '深空蓝',
    dark: true,
    wallpaper:
      'radial-gradient(1200px 700px at 12% 8%, rgba(79,140,255,0.22), transparent 60%), radial-gradient(900px 600px at 88% 18%, rgba(34,211,238,0.16), transparent 60%), linear-gradient(140deg, #0d1119 0%, #10141d 45%, #0a0d14 100%)',
    vars: {
      '--sshgo-bg': '#0f1218',
      '--sshgo-sidebar': '#151a23',
      '--sshgo-panel': '#1a2029',
      '--sshgo-panel-soft': '#202836',
      '--sshgo-border': '#2a3342',
      '--sshgo-text': '#e6eaf2',
      '--sshgo-text-dim': '#8b95a8',
      '--sshgo-primary': '#4f8cff',
      '--sshgo-accent': '#22d3ee',
      '--sshgo-window-head': 'linear-gradient(180deg, #202836, #1a2029)',
      '--sshgo-shadow': '0 18px 48px rgba(0, 0, 0, 0.45)',
    },
    terminal: {
      background: '#0b0e14',
      foreground: '#d7dce5',
      cursor: '#4f8cff',
      selectionBackground: 'rgba(79,140,255,0.35)',
      black: '#1c2230',
      red: '#ff6b6b',
      green: '#3fdd8f',
      yellow: '#f5c451',
      blue: '#4f8cff',
      magenta: '#c792ea',
      cyan: '#22d3ee',
      white: '#d7dce5',
      brightBlack: '#5b6578',
    },
  },
  {
    key: 'graphite',
    name: '石墨黑',
    dark: true,
    wallpaper:
      'radial-gradient(1000px 600px at 20% 0%, rgba(255,255,255,0.07), transparent 60%), linear-gradient(135deg, #0c0c0d 0%, #141416 55%, #0a0a0b 100%)',
    vars: {
      '--sshgo-bg': '#111113',
      '--sshgo-sidebar': '#17171a',
      '--sshgo-panel': '#1c1c20',
      '--sshgo-panel-soft': '#242429',
      '--sshgo-border': '#303036',
      '--sshgo-text': '#ececef',
      '--sshgo-text-dim': '#9a9aa3',
      '--sshgo-primary': '#c7ccd6',
      '--sshgo-accent': '#9aa4b2',
      '--sshgo-window-head': 'linear-gradient(180deg, #242429, #1c1c20)',
      '--sshgo-shadow': '0 18px 48px rgba(0, 0, 0, 0.55)',
    },
    terminal: {
      background: '#0d0d0f',
      foreground: '#e2e2e6',
      cursor: '#d0d4dc',
      selectionBackground: 'rgba(200,205,214,0.28)',
      black: '#202024',
      red: '#f07178',
      green: '#9ece6a',
      yellow: '#e0af68',
      blue: '#9aa4b2',
      magenta: '#c6a0f6',
      cyan: '#7dcfff',
      white: '#e2e2e6',
      brightBlack: '#61616a',
    },
  },
  {
    key: 'ocean',
    name: '深海青',
    dark: true,
    wallpaper:
      'radial-gradient(1100px 650px at 15% 10%, rgba(45,212,191,0.22), transparent 62%), radial-gradient(800px 520px at 85% 20%, rgba(56,189,248,0.16), transparent 60%), linear-gradient(145deg, #061417 0%, #0a1e22 55%, #041014 100%)',
    vars: {
      '--sshgo-bg': '#081a1e',
      '--sshgo-sidebar': '#0c2228',
      '--sshgo-panel': '#0f2a30',
      '--sshgo-panel-soft': '#14343b',
      '--sshgo-border': '#1d434b',
      '--sshgo-text': '#dff7f2',
      '--sshgo-text-dim': '#7fa6a8',
      '--sshgo-primary': '#2dd4bf',
      '--sshgo-accent': '#38bdf8',
      '--sshgo-window-head': 'linear-gradient(180deg, #14343b, #0f2a30)',
      '--sshgo-shadow': '0 18px 48px rgba(0, 0, 0, 0.5)',
    },
    terminal: {
      background: '#041114',
      foreground: '#d6f5ef',
      cursor: '#2dd4bf',
      selectionBackground: 'rgba(45,212,191,0.3)',
      black: '#0d2a30',
      red: '#ff7b72',
      green: '#4ade80',
      yellow: '#facc15',
      blue: '#38bdf8',
      magenta: '#c084fc',
      cyan: '#2dd4bf',
      white: '#d6f5ef',
      brightBlack: '#5b8f92',
    },
  },
  {
    key: 'aurora',
    name: '极光',
    dark: true,
    wallpaper:
      'radial-gradient(1000px 620px at 14% 0%, rgba(168,85,247,0.28), transparent 60%), radial-gradient(900px 600px at 86% 18%, rgba(251,146,60,0.2), transparent 60%), linear-gradient(145deg, #120a1f 0%, #1a1030 52%, #0d0817 100%)',
    vars: {
      '--sshgo-bg': '#140b22',
      '--sshgo-sidebar': '#1a1030',
      '--sshgo-panel': '#221635',
      '--sshgo-panel-soft': '#2b1c42',
      '--sshgo-border': '#3b2a55',
      '--sshgo-text': '#f1e9ff',
      '--sshgo-text-dim': '#a495c4',
      '--sshgo-primary': '#a855f7',
      '--sshgo-accent': '#fb923c',
      '--sshgo-window-head': 'linear-gradient(180deg, #2b1c42, #221635)',
      '--sshgo-shadow': '0 18px 48px rgba(0, 0, 0, 0.55)',
    },
    terminal: {
      background: '#0f0919',
      foreground: '#ece2ff',
      cursor: '#a855f7',
      selectionBackground: 'rgba(168,85,247,0.32)',
      black: '#2a1c40',
      red: '#fb7185',
      green: '#4ade80',
      yellow: '#fbbf24',
      blue: '#a855f7',
      magenta: '#e879f9',
      cyan: '#22d3ee',
      white: '#ece2ff',
      brightBlack: '#6b5a8a',
    },
  },
  {
    key: 'dawn',
    name: '晨曦白',
    dark: false,
    wallpaper:
      'radial-gradient(1100px 700px at 10% 0%, rgba(59,130,246,0.16), transparent 60%), radial-gradient(900px 600px at 90% 10%, rgba(6,182,212,0.12), transparent 60%), linear-gradient(140deg, #eef3fb 0%, #f7f9fd 55%, #e9eef8 100%)',
    vars: {
      '--sshgo-bg': '#eef2f8',
      '--sshgo-sidebar': '#ffffff',
      '--sshgo-panel': '#ffffff',
      '--sshgo-panel-soft': '#f1f4fa',
      '--sshgo-border': '#dbe2ec',
      '--sshgo-text': '#1c2430',
      '--sshgo-text-dim': '#6b7484',
      '--sshgo-primary': '#3b82f6',
      '--sshgo-accent': '#06b6d4',
      '--sshgo-window-head': 'linear-gradient(180deg, #ffffff, #f4f7fc)',
      '--sshgo-shadow': '0 18px 48px rgba(30, 60, 110, 0.16)',
    },
    terminal: {
      background: '#ffffff',
      foreground: '#26303d',
      cursor: '#3b82f6',
      selectionBackground: 'rgba(59,130,246,0.22)',
      black: '#31405a',
      red: '#dc2626',
      green: '#16a34a',
      yellow: '#ca8a04',
      blue: '#2563eb',
      magenta: '#9333ea',
      cyan: '#0891b2',
      white: '#e5e7eb',
      brightBlack: '#8792a6',
    },
  },
  {
    key: 'paper',
    name: '暖纸白',
    dark: false,
    wallpaper:
      'radial-gradient(1000px 650px at 12% 5%, rgba(180,83,9,0.12), transparent 60%), radial-gradient(800px 520px at 88% 12%, rgba(217,119,6,0.1), transparent 60%), linear-gradient(145deg, #f7f2e8 0%, #fbf8f1 55%, #f3ecdf 100%)',
    vars: {
      '--sshgo-bg': '#f6f1e7',
      '--sshgo-sidebar': '#fffdf8',
      '--sshgo-panel': '#fffdf8',
      '--sshgo-panel-soft': '#f5efe3',
      '--sshgo-border': '#e7ddcb',
      '--sshgo-text': '#2b261e',
      '--sshgo-text-dim': '#7c7264',
      '--sshgo-primary': '#b45309',
      '--sshgo-accent': '#d97706',
      '--sshgo-window-head': 'linear-gradient(180deg, #fffdf8, #f7f1e5)',
      '--sshgo-shadow': '0 18px 48px rgba(90, 66, 25, 0.16)',
    },
    terminal: {
      background: '#fffdf8',
      foreground: '#33302a',
      cursor: '#b45309',
      selectionBackground: 'rgba(180,83,9,0.22)',
      black: '#4a4338',
      red: '#b91c1c',
      green: '#15803d',
      yellow: '#a16207',
      blue: '#1d4ed8',
      magenta: '#7e22ce',
      cyan: '#0e7490',
      white: '#e7e0d2',
      brightBlack: '#8c8373',
    },
  },
]

export const themeState = reactive({
  current: localStorage.getItem(STORAGE_KEY) || 'deep-space',
})

export function currentTheme(): ThemePreset {
  return themes.find((t) => t.key === themeState.current) ?? themes[0]
}

export function applyTheme(key: string) {
  const theme = themes.find((t) => t.key === key) ?? themes[0]
  themeState.current = theme.key
  const root = document.documentElement
  for (const [name, value] of Object.entries(theme.vars)) {
    root.style.setProperty(name, value)
  }
  root.style.setProperty('--sshgo-wallpaper', theme.wallpaper)
  root.dataset.theme = theme.key
  root.classList.toggle('dark', theme.dark)
  localStorage.setItem(STORAGE_KEY, theme.key)
}
