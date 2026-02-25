import { useState } from 'react'
import './ConfigManager.css'

interface GameConfig {
  timeScale: number
  startingCash: number
  maxLeverage: number
  tradingFee: number
  marketMakerEnabled: boolean
}

interface RoomConfig {
  roomId: string
  maxPlayers: number
  aiEnabled: boolean
  numberOfFunds: number
}

export function ConfigManager() {
  const [gameConfig, setGameConfig] = useState<GameConfig>({
    timeScale: 360,
    startingCash: 100000,
    maxLeverage: 2.0,
    tradingFee: 0.001,
    marketMakerEnabled: true,
  })

  const [rooms, setRooms] = useState<RoomConfig[]>([
    { roomId: 'room-1', maxPlayers: 50, aiEnabled: true, numberOfFunds: 20 },
    { roomId: 'room-2', maxPlayers: 100, aiEnabled: true, numberOfFunds: 30 },
  ])

  const [newRoom, setNewRoom] = useState<Partial<RoomConfig>>({
    maxPlayers: 50,
    aiEnabled: true,
    numberOfFunds: 20,
  })

  const handleGameConfigChange = (key: keyof GameConfig, value: any) => {
    setGameConfig(prev => ({ ...prev, [key]: value }))
  }

  const handleSaveGameConfig = () => {
    console.log('Saving game config:', gameConfig)
    alert('Game configuration saved!')
  }

  const handleCreateRoom = () => {
    const roomId = `room-${rooms.length + 1}`
    setRooms(prev => [...prev, { ...newRoom, roomId } as RoomConfig])
    alert(`Room ${roomId} created!`)
  }

  const handleDeleteRoom = (roomId: string) => {
    if (confirm(`Delete room ${roomId}?`)) {
      setRooms(prev => prev.filter(r => r.roomId !== roomId))
    }
  }

  return (
    <div className="config-manager">
      <section className="config-section">
        <h2>Game Parameters</h2>
        <div className="config-form">
          <div className="form-group">
            <label>Time Scale (real seconds = game hours)</label>
            <input
              type="number"
              value={gameConfig.timeScale}
              onChange={(e) => handleGameConfigChange('timeScale', parseFloat(e.target.value))}
            />
            <span className="help-text">360 = 10 seconds real time = 1 hour game time</span>
          </div>

          <div className="form-group">
            <label>Starting Cash ($)</label>
            <input
              type="number"
              value={gameConfig.startingCash}
              onChange={(e) => handleGameConfigChange('startingCash', parseFloat(e.target.value))}
            />
          </div>

          <div className="form-group">
            <label>Max Leverage</label>
            <input
              type="number"
              step="0.1"
              value={gameConfig.maxLeverage}
              onChange={(e) => handleGameConfigChange('maxLeverage', parseFloat(e.target.value))}
            />
          </div>

          <div className="form-group">
            <label>Trading Fee (%)</label>
            <input
              type="number"
              step="0.001"
              value={gameConfig.tradingFee * 100}
              onChange={(e) => handleGameConfigChange('tradingFee', parseFloat(e.target.value) / 100)}
            />
          </div>

          <div className="form-group checkbox">
            <label>
              <input
                type="checkbox"
                checked={gameConfig.marketMakerEnabled}
                onChange={(e) => handleGameConfigChange('marketMakerEnabled', e.target.checked)}
              />
              Enable Market Maker
            </label>
          </div>

          <button className="btn btn-primary" onClick={handleSaveGameConfig}>
            Save Configuration
          </button>
        </div>
      </section>

      <section className="config-section">
        <h2>Room Management</h2>
        
        <div className="room-list">
          <h3>Active Rooms</h3>
          {rooms.map(room => (
            <div key={room.roomId} className="room-item">
              <div className="room-info">
                <div className="room-id">{room.roomId}</div>
                <div className="room-details">
                  <span>Max Players: {room.maxPlayers}</span>
                  <span>AI: {room.aiEnabled ? 'Enabled' : 'Disabled'}</span>
                  <span>Funds: {room.numberOfFunds}</span>
                </div>
              </div>
              <button 
                className="btn btn-danger btn-sm"
                onClick={() => handleDeleteRoom(room.roomId)}
              >
                Delete
              </button>
            </div>
          ))}
        </div>

        <div className="create-room">
          <h3>Create New Room</h3>
          <div className="config-form">
            <div className="form-group">
              <label>Max Players</label>
              <input
                type="number"
                value={newRoom.maxPlayers}
                onChange={(e) => setNewRoom(prev => ({ ...prev, maxPlayers: parseInt(e.target.value) }))}
              />
            </div>

            <div className="form-group">
              <label>Number of AI Funds</label>
              <input
                type="number"
                value={newRoom.numberOfFunds}
                onChange={(e) => setNewRoom(prev => ({ ...prev, numberOfFunds: parseInt(e.target.value) }))}
              />
            </div>

            <div className="form-group checkbox">
              <label>
                <input
                  type="checkbox"
                  checked={newRoom.aiEnabled}
                  onChange={(e) => setNewRoom(prev => ({ ...prev, aiEnabled: e.target.checked }))}
                />
                Enable AI
              </label>
            </div>

            <button className="btn btn-primary" onClick={handleCreateRoom}>
              Create Room
            </button>
          </div>
        </div>
      </section>

      <section className="config-section">
        <h2>Player Management</h2>
        <div className="player-list">
          <table className="player-table">
            <thead>
              <tr>
                <th>Player ID</th>
                <th>Username</th>
                <th>Room</th>
                <th>Cash</th>
                <th>Portfolio</th>
                <th>Actions</th>
              </tr>
            </thead>
            <tbody>
              <tr>
                <td>player-001</td>
                <td>Alice</td>
                <td>room-1</td>
                <td>$95,432</td>
                <td>$124,567</td>
                <td>
                  <button className="btn btn-sm">Kick</button>
                </td>
              </tr>
              <tr>
                <td>player-002</td>
                <td>Bob</td>
                <td>room-1</td>
                <td>$102,890</td>
                <td>$98,234</td>
                <td>
                  <button className="btn btn-sm">Kick</button>
                </td>
              </tr>
              <tr>
                <td>player-003</td>
                <td>Charlie</td>
                <td>room-2</td>
                <td>$88,123</td>
                <td>$156,789</td>
                <td>
                  <button className="btn btn-sm">Kick</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </section>
    </div>
  )
}
