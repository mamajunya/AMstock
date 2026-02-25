import { useState } from 'react'
import { useServerStore } from '../store/serverStore'
import './ServerSelect.css'

interface ServerSelectProps {
  onConfirm: () => void
}

export function ServerSelect({ onConfirm }: ServerSelectProps) {
  const { setServerHost } = useServerStore()
  const [host, setHost] = useState(localStorage.getItem('serverHost') || '')
  const [testing, setTesting] = useState(false)
  const [status, setStatus] = useState<'idle' | 'success' | 'error'>('idle')
  const [errorMsg, setErrorMsg] = useState('')

  const isRemoteAccess = window.location.hostname !== 'localhost' && window.location.hostname !== '127.0.0.1'

  const testAndConnect = async (serverHost: string) => {
    setTesting(true)
    setStatus('idle')
    setErrorMsg('')

    try {
      let url: string
      if (serverHost === '__current__') {
        url = `${window.location.origin}/health`
      } else {
        const cleanHost = serverHost.trim().replace(/^https?:\/\//, '').replace(/\/+$/, '')
        if (!cleanHost) {
          setErrorMsg('请输入服务器地址')
          setTesting(false)
          return
        }
        url = `http://${cleanHost}/health`
      }

      const controller = new AbortController()
      const timeout = setTimeout(() => controller.abort(), 5000)
      const resp = await fetch(url, { signal: controller.signal })
      clearTimeout(timeout)

      if (resp.ok) {
        setStatus('success')
        if (serverHost === '__current__') {
          setServerHost('__current__')
        } else {
          setServerHost(serverHost.trim().replace(/^https?:\/\//, '').replace(/\/+$/, ''))
        }
        setTimeout(() => onConfirm(), 600)
      } else {
        setStatus('error')
        setErrorMsg(`服务器返回 ${resp.status}`)
      }
    } catch (e: any) {
      setStatus('error')
      if (e.name === 'AbortError') {
        setErrorMsg('连接超时 (5秒)')
      } else {
        setErrorMsg('无法连接到服务器')
      }
    } finally {
      setTesting(false)
    }
  }

  const handleCurrentServer = () => {
    setHost('__current__')
    testAndConnect('__current__')
  }

  const handleLocalhost = () => {
    setHost('localhost:8080')
    testAndConnect('localhost:8080')
  }

  return (
    <div className="server-select-container">
      <div className="server-select-box">
        <h1>AMstock</h1>
        <p className="subtitle">AI 驱动的股票交易模拟游戏</p>

        <div className="server-section">
          <label className="server-label">🖥️ 选择服务器</label>

          {/* 当前服务器 - 远程访问时推荐 */}
          <button
            className={`server-option current ${isRemoteAccess ? 'recommended' : ''}`}
            onClick={handleCurrentServer}
            disabled={testing}
          >
            <span className="option-icon">🌐</span>
            <div className="option-text">
              <span className="option-title">
                当前服务器 {isRemoteAccess && <span className="recommend-badge">推荐</span>}
              </span>
              <span className="option-desc">{window.location.host}</span>
            </div>
            {status === 'success' && host === '__current__' && <span className="check">✓</span>}
          </button>

          {/* 本地服务器 */}
          <button
            className="server-option local"
            onClick={handleLocalhost}
            disabled={testing}
            style={{ marginTop: '8px' }}
          >
            <span className="option-icon">🏠</span>
            <div className="option-text">
              <span className="option-title">本地服务器</span>
              <span className="option-desc">localhost:8080</span>
            </div>
            {status === 'success' && host === 'localhost:8080' && <span className="check">✓</span>}
          </button>

          <div className="divider">
            <span>或输入自定义地址</span>
          </div>

          <div className="custom-server">
            <input
              type="text"
              placeholder="IP:端口  例如 192.168.1.100:8080"
              value={host === '__current__' ? '' : host}
              onChange={(e) => { setHost(e.target.value); setStatus('idle'); setErrorMsg('') }}
              onKeyDown={(e) => e.key === 'Enter' && testAndConnect(host)}
              disabled={testing}
            />
            <button
              className="connect-btn"
              onClick={() => testAndConnect(host)}
              disabled={testing || !host.trim() || host === '__current__'}
            >
              {testing ? '连接中...' : '连接'}
            </button>
          </div>

          {status === 'success' && (
            <div className="server-status success">✅ 连接成功</div>
          )}
          {status === 'error' && (
            <div className="server-status error">❌ {errorMsg}</div>
          )}
        </div>
      </div>
    </div>
  )
}
