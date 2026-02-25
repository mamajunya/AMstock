import { create } from 'zustand'

interface ServerState {
  serverHost: string | null // e.g. "192.168.1.100:8080", "localhost:8080", or "__current__" for same-origin
  setServerHost: (host: string) => void
  clearServer: () => void
  getApiUrl: () => string
  getWsUrl: () => string
}

export const useServerStore = create<ServerState>((set, get) => ({
  serverHost: localStorage.getItem('serverHost'),

  setServerHost: (host: string) => {
    localStorage.setItem('serverHost', host)
    set({ serverHost: host })
  },

  clearServer: () => {
    localStorage.removeItem('serverHost')
    set({ serverHost: null })
  },

  getApiUrl: () => {
    const host = get().serverHost
    // 当前服务器模式：用相对路径，走 nginx 反向代理
    if (host === '__current__') {
      return `${window.location.origin}/api`
    }
    // 自定义服务器模式：直连 gateway
    const h = host || 'localhost:8080'
    return `http://${h}/api`
  },

  getWsUrl: () => {
    const host = get().serverHost
    // 当前服务器模式：用当前页面的 host，走 nginx 反向代理
    if (host === '__current__') {
      const wsProtocol = window.location.protocol === 'https:' ? 'wss' : 'ws'
      return `${wsProtocol}://${window.location.host}/ws`
    }
    // 自定义服务器模式：直连 gateway
    const h = host || 'localhost:8080'
    return `ws://${h}/ws`
  },
}))
