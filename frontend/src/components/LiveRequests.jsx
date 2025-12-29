import React, { useState, useEffect, useRef } from 'react'
import RequestDetails from './RequestDetails'
import ReplayForm from './ReplayForm'

function LiveRequests({ endpointId, endpointUrl, onReset }) {
  const [requests, setRequests] = useState([])
  const [selectedRequest, setSelectedRequest] = useState(null)
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState(null)
  const wsRef = useRef(null)
  const [wsConnected, setWsConnected] = useState(false)

  useEffect(() => {
    // Load initial requests
    const loadRequests = async () => {
      try {
        const response = await fetch(`/api/endpoints/${endpointId}/requests`)
        if (!response.ok) {
          throw new Error('Failed to load requests')
        }
        const data = await response.json()
        setRequests(data.requests || [])
      } catch (err) {
        setError(err.message)
      } finally {
        setLoading(false)
      }
    }

    loadRequests()

    // Connect to WebSocket
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'
    const wsUrl = `${protocol}//${window.location.host}/ws/endpoints/${endpointId}`
    const ws = new WebSocket(wsUrl)

    ws.onopen = () => {
      setWsConnected(true)
    }

    ws.onmessage = (event) => {
      try {
        const message = JSON.parse(event.data)
        if (message.type === 'new_request') {
          setRequests((prev) => [message.data, ...prev])
        }
      } catch (err) {
        console.error('Error parsing WebSocket message:', err)
      }
    }

    ws.onerror = (err) => {
      console.error('WebSocket error:', err)
      setWsConnected(false)
    }

    ws.onclose = () => {
      setWsConnected(false)
    }

    wsRef.current = ws

    return () => {
      if (wsRef.current) {
        wsRef.current.close()
      }
    }
  }, [endpointId])

  const getMethodClass = (method) => {
    const methodLower = method.toLowerCase()
    if (methodLower === 'get') return 'method-get'
    if (methodLower === 'post') return 'method-post'
    if (methodLower === 'put') return 'method-put'
    if (methodLower === 'delete') return 'method-delete'
    if (methodLower === 'patch') return 'method-patch'
    return 'method-other'
  }

  const formatDate = (dateString) => {
    return new Date(dateString).toLocaleString()
  }

  return (
    <div>
      <div className="card">
        <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
          <div>
            <h2>Endpoint: {endpointId}</h2>
            <p style={{ marginTop: '10px', color: '#666', fontFamily: 'monospace', fontSize: '14px' }}>
              {endpointUrl}
            </p>
          </div>
          <div>
            <span className={`badge ${wsConnected ? 'badge-success' : 'badge-error'}`}>
              {wsConnected ? 'Connected' : 'Disconnected'}
            </span>
            <button
              className="button"
              onClick={onReset}
              style={{ marginLeft: '10px' }}
            >
              New Endpoint
            </button>
          </div>
        </div>

        <div style={{ padding: '10px', background: '#e7f3ff', borderRadius: '4px', marginBottom: '20px' }}>
          <strong>Copy this URL and send requests to it:</strong>
          <div style={{ marginTop: '5px', fontFamily: 'monospace', fontSize: '14px' }}>
            {endpointUrl}
          </div>
        </div>
      </div>

      {loading && <div className="card">Loading requests...</div>}
      {error && (
        <div className="card" style={{ background: '#fee', color: '#c33' }}>
          Error: {error}
        </div>
      )}

      {!loading && !error && (
        <div className="card">
          <h3>Captured Requests ({requests.length})</h3>
          {requests.length === 0 ? (
            <p style={{ color: '#666', marginTop: '20px' }}>
              No requests captured yet. Send a request to the endpoint URL above.
            </p>
          ) : (
            <table className="table">
              <thead>
                <tr>
                  <th>Method</th>
                  <th>Time</th>
                  <th>IP</th>
                  <th>Actions</th>
                </tr>
              </thead>
              <tbody>
                {requests.map((req) => (
                  <tr
                    key={req.id}
                    onClick={() => setSelectedRequest(req)}
                    style={{ cursor: 'pointer' }}
                  >
                    <td>
                      <span className={`method-badge ${getMethodClass(req.method)}`}>
                        {req.method}
                      </span>
                    </td>
                    <td>{formatDate(req.created_at)}</td>
                    <td>{req.remote_ip}</td>
                    <td>
                      <button
                        className="button"
                        onClick={(e) => {
                          e.stopPropagation()
                          setSelectedRequest(req)
                        }}
                        style={{ padding: '5px 10px', fontSize: '12px' }}
                      >
                        View
                      </button>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          )}
        </div>
      )}

      {selectedRequest && (
        <div>
          <RequestDetails
            request={selectedRequest}
            onClose={() => setSelectedRequest(null)}
          />
          <ReplayForm
            request={selectedRequest}
            onClose={() => setSelectedRequest(null)}
          />
        </div>
      )}
    </div>
  )
}

export default LiveRequests

