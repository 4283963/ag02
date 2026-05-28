import React, { useState, useEffect } from 'react';
import axios from 'axios';
import { LineChart, Line, XAxis, YAxis, CartesianGrid, Tooltip, ResponsiveContainer, ReferenceLine } from 'recharts';

const API_BASE = 'http://localhost:8080/api/v1';

const PET_TYPES = [
  { value: 'dog', label: '🐕 小型犬', isLargeDog: false },
  { value: 'alaskan_malamute', label: '🐺 阿拉斯加（大型长毛犬）', isLargeDog: true },
  { value: 'samoyed', label: '🦊 萨摩耶（大型长毛犬）', isLargeDog: true },
  { value: 'golden_retriever', label: '🐶 金毛（大型长毛犬）', isLargeDog: true },
  { value: 'labrador', label: '🐕‍🦺 拉布拉多（大型犬）', isLargeDog: true },
  { value: 'husky', label: '🐺 哈士奇（大型长毛犬）', isLargeDog: true },
  { value: 'german_shepherd', label: '🐕 德国牧羊犬（大型犬）', isLargeDog: true },
  { value: 'border_collie', label: '🐶 边境牧羊犬（大型犬）', isLargeDog: true },
  { value: 'cat', label: '🐱 猫咪', isLargeDog: false },
  { value: 'other', label: '🐾 其他', isLargeDog: false },
];

const getPetTypeLabel = (value) => {
  const type = PET_TYPES.find(t => t.value === value);
  return type ? type.label : value;
};

const isLargeLongHairDog = (value) => {
  const type = PET_TYPES.find(t => t.value === value);
  return type ? type.isLargeDog : false;
};

function App() {
  const [bathrooms, setBathrooms] = useState([]);
  const [selectedBathroom, setSelectedBathroom] = useState(null);
  const [petName, setPetName] = useState('');
  const [petType, setPetType] = useState('dog');
  const [targetTemp, setTargetTemp] = useState(38);
  const [activeBooking, setActiveBooking] = useState(null);
  const [bookings, setBookings] = useState([]);
  const [tempLogs, setTempLogs] = useState([]);
  const [selectedBookingId, setSelectedBookingId] = useState(null);

  useEffect(() => {
    fetchBathrooms();
    fetchBookings();
  }, []);

  useEffect(() => {
    if (activeBooking && (activeBooking.status === 'heating' || activeBooking.status === 'ready')) {
      const interval = setInterval(() => {
        fetchBookingStatus(activeBooking.id);
        fetchTempLogs(activeBooking.id);
      }, 2000);
      return () => clearInterval(interval);
    }
  }, [activeBooking]);

  useEffect(() => {
    if (selectedBookingId) {
      fetchTempLogs(selectedBookingId);
      const interval = setInterval(() => {
        fetchTempLogs(selectedBookingId);
      }, 2000);
      return () => clearInterval(interval);
    }
  }, [selectedBookingId]);

  const fetchBathrooms = async () => {
    try {
      const res = await axios.get(`${API_BASE}/bathrooms`);
      setBathrooms(res.data);
    } catch (err) {
      console.error('获取洗澡房列表失败:', err);
    }
  };

  const fetchBookings = async () => {
    try {
      const res = await axios.get(`${API_BASE}/bookings`);
      setBookings(res.data);
      const active = res.data.find(b => b.status === 'heating' || b.status === 'ready');
      if (active) {
        setActiveBooking(active);
        setSelectedBookingId(active.id);
      }
    } catch (err) {
      console.error('获取预约列表失败:', err);
    }
  };

  const fetchBookingStatus = async (id) => {
    try {
      const res = await axios.get(`${API_BASE}/bookings/${id}`);
      setActiveBooking(res.data);
      fetchBookings();
    } catch (err) {
      console.error('获取预约状态失败:', err);
    }
  };

  const fetchTempLogs = async (id) => {
    try {
      const res = await axios.get(`${API_BASE}/bookings/${id}/templogs`);
      setTempLogs(res.data.slice(-30));
    } catch (err) {
      console.error('获取温度日志失败:', err);
    }
  };

  const handleSubmit = async (e) => {
    e.preventDefault();
    if (!selectedBathroom || !petName) return;

    try {
      const res = await axios.post(`${API_BASE}/bookings`, {
        bathroom_id: selectedBathroom.id,
        pet_name: petName,
        pet_type: petType,
        target_temp: targetTemp
      });
      setActiveBooking(res.data);
      setSelectedBookingId(res.data.id);
      setPetName('');
      setSelectedBathroom(null);
      fetchBathrooms();
      fetchBookings();
    } catch (err) {
      alert('提交预约失败: ' + (err.response?.data?.error || err.message));
    }
  };

  const handleComplete = async (id) => {
    try {
      await axios.post(`${API_BASE}/bookings/${id}/complete`);
      setActiveBooking(null);
      setTempLogs([]);
      fetchBathrooms();
      fetchBookings();
    } catch (err) {
      alert('结束预约失败: ' + (err.response?.data?.error || err.message));
    }
  };

  const getStatusText = (status) => {
    const map = {
      'pending': '等待中',
      'heating': '加热中',
      'ready': '温度就绪',
      'completed': '已完成'
    };
    return map[status] || status;
  };

  const getStatusClass = (status) => {
    return `status-${status}`;
  };

  const chartData = tempLogs.map(log => ({
    ...log,
    time: new Date(log.timestamp).toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit', second: '2-digit' })
  }));

  return (
    <div className="app-container">
      <header className="app-header">
        <h1>🐾 宠物店洗澡房热水控制系统</h1>
        <p>智能温控 · 实时监控 · 为宠物提供舒适的洗澡体验</p>
      </header>

      <div className="main-content">
        <div>
          {!activeBooking ? (
            <div className="card">
              <h2>🚿 预约洗澡</h2>
              <form onSubmit={handleSubmit}>
                <div className="form-group">
                  <label>选择洗澡房</label>
                  <div className="bathroom-list">
                    {bathrooms.map(bathroom => (
                      <div
                        key={bathroom.id}
                        className={`bathroom-item ${selectedBathroom?.id === bathroom.id ? 'selected' : ''} ${bathroom.status !== 'idle' ? 'occupied' : ''}`}
                        onClick={() => bathroom.status === 'idle' && setSelectedBathroom(bathroom)}
                      >
                        <div className="bathroom-name">{bathroom.name}</div>
                        <span className={`bathroom-status status-${bathroom.status}`}>
                          {bathroom.status === 'idle' ? '空闲' : '使用中'}
                        </span>
                      </div>
                    ))}
                  </div>
                </div>

                <div className="form-group">
                  <label>宠物名称</label>
                  <input
                    type="text"
                    value={petName}
                    onChange={(e) => setPetName(e.target.value)}
                    placeholder="请输入宠物名称"
                    required
                  />
                </div>

                <div className="form-group">
                  <label>宠物类型</label>
                  <select value={petType} onChange={(e) => setPetType(e.target.value)}>
                    {PET_TYPES.map(type => (
                      <option key={type.value} value={type.value}>{type.label}</option>
                    ))}
                  </select>
                </div>

                {isLargeLongHairDog(petType) && (
                  <div style={{
                    background: 'linear-gradient(135deg, #667eea 0%, #764ba2 100%)',
                    color: 'white',
                    padding: '12px 16px',
                    borderRadius: '8px',
                    marginBottom: '16px',
                    fontSize: '0.9rem',
                    boxShadow: '0 4px 12px rgba(102,126,234,0.3)'
                  }}>
                    ⚠️ <strong>长毛犬耐凉模式</strong>：系统已自动将目标水温降低 2°C，保护爱宠毛发健康
                  </div>
                )}

                <div className="form-group">
                  <label>
                    目标水温: {targetTemp}°C
                    {isLargeLongHairDog(petType) && (
                      <span style={{ color: '#764ba2', marginLeft: '8px', fontSize: '0.85rem' }}>
                        (实际下发: {targetTemp - 2}°C)
                      </span>
                    )}
                  </label>
                  <input
                    type="range"
                    min="30"
                    max="45"
                    step="0.5"
                    value={targetTemp}
                    onChange={(e) => setTargetTemp(parseFloat(e.target.value))}
                  />
                </div>

                <button type="submit" className="btn btn-primary" disabled={!selectedBathroom || !petName}>
                  🔥 启动加热系统
                </button>
              </form>
            </div>
          ) : (
            <div className="card">
              <h2>🌡️ 温度监控中</h2>

              <div className="temp-display">
                <div className="temp-value">{activeBooking.current_temp.toFixed(1)}°C</div>
                <div className="temp-label">当前回水温度</div>
                {activeBooking.temp_mode && (
                  <div style={{
                    marginTop: '12px',
                    padding: '8px 16px',
                    background: 'rgba(255,255,255,0.25)',
                    borderRadius: '20px',
                    fontSize: '0.9rem',
                    fontWeight: '600'
                  }}>
                    ❄️ {activeBooking.temp_mode}
                  </div>
                )}
              </div>

              <div className="booking-info">
                <div className="booking-info-row">
                  <span className="booking-info-label">宠物名称</span>
                  <span className="booking-info-value">{activeBooking.pet_name}</span>
                </div>
                <div className="booking-info-row">
                  <span className="booking-info-label">宠物类型</span>
                  <span className="booking-info-value">{getPetTypeLabel(activeBooking.pet_type)}</span>
                </div>
                <div className="booking-info-row">
                  <span className="booking-info-label">目标温度</span>
                  <span className="booking-info-value">
                    {activeBooking.target_temp}°C
                    {activeBooking.temp_mode && (
                      <span style={{ color: '#764ba2', fontSize: '0.8rem', marginLeft: '6px' }}>
                        (已降低 2°C)
                      </span>
                    )}
                  </span>
                </div>
                <div className="booking-info-row">
                  <span className="booking-info-label">当前状态</span>
                  <span className={`status-badge ${getStatusClass(activeBooking.status)}`}>
                    {getStatusText(activeBooking.status)}
                  </span>
                </div>
                <div className="booking-info-row">
                  <span className="booking-info-label">锅炉状态</span>
                  <span className="status-badge status-heating">
                    {activeBooking.boiler_status === 'running' ? '运行中' : '已关闭'}
                  </span>
                </div>
              </div>

              <button
                className="btn btn-danger"
                onClick={() => handleComplete(activeBooking.id)}
              >
                ✅ 完成洗澡，关闭系统
              </button>
            </div>
          )}
        </div>

        <div>
          <div className="card">
            <h2>📊 温度曲线</h2>
            {chartData.length > 0 ? (
              <div className="chart-container">
                <ResponsiveContainer width="100%" height="100%">
                  <LineChart data={chartData}>
                    <CartesianGrid strokeDasharray="3 3" stroke="#eee" />
                    <XAxis dataKey="time" tick={{ fontSize: 11 }} />
                    <YAxis domain={[30, 45]} tick={{ fontSize: 11 }} />
                    <Tooltip
                      formatter={(value) => [`${value.toFixed(1)}°C`, '温度']}
                      labelFormatter={(label) => `时间: ${label}`}
                    />
                    <ReferenceLine y={activeBooking?.target_temp || 38} stroke="#764ba2" strokeDasharray="5 5" label="目标温度" />
                    <Line
                      type="monotone"
                      dataKey="temp"
                      stroke="#667eea"
                      strokeWidth={3}
                      dot={false}
                      name="水温"
                    />
                  </LineChart>
                </ResponsiveContainer>
              </div>
            ) : (
              <p style={{ textAlign: 'center', color: '#999', padding: '40px' }}>
                暂无温度数据，请先启动预约
              </p>
            )}
          </div>

          <div className="card" style={{ marginTop: '20px' }}>
            <h2>📋 预约记录</h2>
            <div className="booking-list">
              {bookings.length === 0 ? (
                <p style={{ textAlign: 'center', color: '#999', padding: '20px' }}>暂无预约记录</p>
              ) : (
                bookings.map(booking => (
                  <div
                    key={booking.id}
                    className={`booking-item ${selectedBookingId === booking.id ? 'active' : ''}`}
                    onClick={() => {
                      setSelectedBookingId(booking.id);
                      fetchTempLogs(booking.id);
                    }}
                  >
                    <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center' }}>
                      <div>
                        <strong>{booking.pet_name}</strong>
                        <span style={{ marginLeft: '10px', color: '#888', fontSize: '0.9rem' }}>
                          {getPetTypeLabel(booking.pet_type)}
                        </span>
                      </div>
                      <span className={`status-badge ${getStatusClass(booking.status)}`}>
                        {getStatusText(booking.status)}
                      </span>
                    </div>
                    <div style={{ marginTop: '8px', fontSize: '0.85rem', color: '#666' }}>
                      目标温度: {booking.target_temp}°C | 当前温度: {booking.current_temp.toFixed(1)}°C
                    </div>
                    {booking.temp_mode && (
                      <div style={{ marginTop: '4px', fontSize: '0.8rem', color: '#764ba2', fontWeight: '500' }}>
                        ❄️ {booking.temp_mode}
                      </div>
                    )}
                    <div style={{ marginTop: '4px', fontSize: '0.8rem', color: '#999' }}>
                      创建时间: {new Date(booking.created_at).toLocaleString('zh-CN')}
                    </div>
                  </div>
                ))
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

export default App;
