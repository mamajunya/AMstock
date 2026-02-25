import { useState } from 'react'
import { useServerStore } from '../store/serverStore'
import './Login.css'

interface LoginProps {
  onLogin: (playerID: string, username: string) => void
  onSwitchServer: () => void
}

type ViewMode = 'login' | 'register' | 'reset'

export function Login({ onLogin, onSwitchServer }: LoginProps) {
  const [mode, setMode] = useState<ViewMode>('login')
  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [resetCode, setResetCode] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState('')
  const [resetStep, setResetStep] = useState<'email' | 'code'>('email')

  const { getApiUrl, serverHost } = useServerStore()
  const apiUrl = getApiUrl()

  const handleLogin = async () => {
    if (!username || !password) {
      setError('请输入用户名和密码')
      return
    }

    setLoading(true)
    setError('')

    try {
      const response = await fetch(`${apiUrl}/auth/login`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, password }),
      })

      if (!response.ok) {
        const text = await response.text()
        throw new Error(text || '登录失败')
      }

      const data = await response.json()
      onLogin(data.player_id, data.username)
    } catch (err) {
      setError(err instanceof Error ? err.message : '登录失败')
    } finally {
      setLoading(false)
    }
  }

  const handleRegister = async () => {
    if (!username || !email || !password || !confirmPassword) {
      setError('请填写所有字段')
      return
    }

    if (password !== confirmPassword) {
      setError('两次输入的密码不一致')
      return
    }

    setLoading(true)
    setError('')

    try {
      const response = await fetch(`${apiUrl}/auth/register`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ username, email, password, confirm_password: confirmPassword }),
      })

      if (!response.ok) {
        const text = await response.text()
        throw new Error(text || '注册失败')
      }

      const data = await response.json()
      onLogin(data.player_id, data.username)
    } catch (err) {
      setError(err instanceof Error ? err.message : '注册失败')
    } finally {
      setLoading(false)
    }
  }

  const handleResetRequest = async () => {
    if (!email) {
      setError('请输入邮箱地址')
      return
    }

    setLoading(true)
    setError('')

    try {
      const response = await fetch(`${apiUrl}/auth/reset-password-request`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email }),
      })

      if (!response.ok) {
        const text = await response.text()
        throw new Error(text || '发送失败')
      }

      setResetStep('code')
    } catch (err) {
      setError(err instanceof Error ? err.message : '发送失败')
    } finally {
      setLoading(false)
    }
  }

  const handleResetPassword = async () => {
    if (!email || !resetCode || !newPassword) {
      setError('请填写所有字段')
      return
    }

    setLoading(true)
    setError('')

    try {
      const response = await fetch(`${apiUrl}/auth/reset-password`, {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ email, code: resetCode, new_password: newPassword }),
      })

      if (!response.ok) {
        const text = await response.text()
        throw new Error(text || '重置失败')
      }

      setMode('login')
      setResetStep('email')
      setError('')
      alert('密码重置成功，请登录')
    } catch (err) {
      setError(err instanceof Error ? err.message : '重置失败')
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="login-container">
      <div className="login-box">
        <h1>AMstock</h1>
        <p className="subtitle">AI 驱动的股票交易模拟游戏</p>
        <div className="server-info">
          <span className="server-badge">🖥️ {serverHost === '__current__' ? window.location.host : (serverHost || 'localhost:8080')}</span>
          <button className="link-button" onClick={onSwitchServer}>切换服务器</button>
        </div>

        {mode === 'login' && (
          <div className="login-form">
            <input
              type="text"
              placeholder="用户名"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleLogin()}
              disabled={loading}
            />
            <input
              type="password"
              placeholder="密码"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleLogin()}
              disabled={loading}
            />
            <button onClick={handleLogin} disabled={loading}>
              {loading ? '登录中...' : '登录'}
            </button>
            <div className="links">
              <button className="link-button" onClick={() => setMode('register')}>
                没有账号？去注册
              </button>
              <button className="link-button" onClick={() => setMode('reset')}>
                忘记密码？
              </button>
            </div>
          </div>
        )}

        {mode === 'register' && (
          <div className="login-form">
            <input
              type="text"
              placeholder="用户名 (3-20个字符)"
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              disabled={loading}
            />
            <input
              type="email"
              placeholder="邮箱地址"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              disabled={loading}
            />
            <input
              type="password"
              placeholder="密码 (至少6个字符)"
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              disabled={loading}
            />
            <input
              type="password"
              placeholder="确认密码"
              value={confirmPassword}
              onChange={(e) => setConfirmPassword(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleRegister()}
              disabled={loading}
            />
            <button onClick={handleRegister} disabled={loading}>
              {loading ? '注册中...' : '注册'}
            </button>
            <div className="links">
              <button className="link-button" onClick={() => setMode('login')}>
                已有账号？去登录
              </button>
            </div>
          </div>
        )}

        {mode === 'reset' && resetStep === 'email' && (
          <div className="login-form">
            <input
              type="email"
              placeholder="输入注册邮箱"
              value={email}
              onChange={(e) => setEmail(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleResetRequest()}
              disabled={loading}
            />
            <button onClick={handleResetRequest} disabled={loading}>
              {loading ? '发送中...' : '发送验证码'}
            </button>
            <div className="links">
              <button className="link-button" onClick={() => setMode('login')}>
                返回登录
              </button>
            </div>
          </div>
        )}

        {mode === 'reset' && resetStep === 'code' && (
          <div className="login-form">
            <div className="email-display">{email}</div>
            <input
              type="text"
              placeholder="输入6位验证码"
              value={resetCode}
              onChange={(e) => setResetCode(e.target.value.replace(/\D/g, '').slice(0, 6))}
              disabled={loading}
              maxLength={6}
            />
            <input
              type="password"
              placeholder="新密码"
              value={newPassword}
              onChange={(e) => setNewPassword(e.target.value)}
              onKeyPress={(e) => e.key === 'Enter' && handleResetPassword()}
              disabled={loading}
            />
            <button onClick={handleResetPassword} disabled={loading}>
              {loading ? '重置中...' : '重置密码'}
            </button>
            <div className="links">
              <button className="link-button" onClick={() => setResetStep('email')}>
                重新发送
              </button>
              <button className="link-button" onClick={() => setMode('login')}>
                返回登录
              </button>
            </div>
          </div>
        )}

        {error && <div className="error-message">{error}</div>}
      </div>
    </div>
  )
}
