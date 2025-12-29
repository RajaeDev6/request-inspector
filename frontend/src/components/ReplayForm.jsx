import React, { useState } from 'react'

function ReplayForm({ request, onClose }) {
  const [targetUrl, setTargetUrl] = useState('')
  const [customHeaders, setCustomHeaders] = useState('')
  const [customBody, setCustomBody] = useState('')
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState(null)
  const [error, setError] = useState(null)

  const handleReplay = async () => {
    if (!targetUrl.trim()) {
      setError('Target URL is required')
      return
    }

    setLoading(true)
    setError(null)
    setResult(null)

    try {
      const headers = customHeaders.trim()
        ? customHeaders.split('\n').reduce((acc, line) => {
            const [key, ...valueParts] = line.split(':')
            if (key && valueParts.length > 0) {
              acc[key.trim()] = valueParts.join(':').trim()
            }
            return acc
          }, {})
        : undefined

      const body = customBody.trim() || undefined

      const response = await fetch(`/api/replay/${request.id}`, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          target_url: targetUrl,
          headers,
          body,
        }),
      })

      if (!response.ok) {
        const errorData = await response.json().catch(() => ({ error: 'Unknown error' }))
        throw new Error(errorData.error || 'Failed to replay request')
      }

      const data = await response.json()
      setResult(data)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="card">
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
        <h3>Replay Request</h3>
        <button className="button" onClick={onClose} style={{ padding: '5px 15px' }}>
          Close
        </button>
      </div>

      <div style={{ marginBottom: '20px' }}>
        <label className="label">Target URL *</label>
        <input
          type="text"
          className="input"
          value={targetUrl}
          onChange={(e) => setTargetUrl(e.target.value)}
          placeholder="https://example.com/api/endpoint"
        />
      </div>

      <div style={{ marginBottom: '20px' }}>
        <label className="label">Custom Headers (optional)</label>
        <p style={{ fontSize: '12px', color: '#666', marginBottom: '5px' }}>
          Format: One header per line, e.g., "Content-Type: application/json"
        </p>
        <textarea
          className="textarea"
          value={customHeaders}
          onChange={(e) => setCustomHeaders(e.target.value)}
          placeholder="Content-Type: application/json&#10;Authorization: Bearer token"
          style={{ minHeight: '100px' }}
        />
      </div>

      <div style={{ marginBottom: '20px' }}>
        <label className="label">Custom Body (optional)</label>
        <p style={{ fontSize: '12px', color: '#666', marginBottom: '5px' }}>
          Leave empty to use original body
        </p>
        <textarea
          className="textarea"
          value={customBody}
          onChange={(e) => setCustomBody(e.target.value)}
          placeholder="Leave empty to use original request body"
          style={{ minHeight: '150px' }}
        />
      </div>

      {error && (
        <div style={{ padding: '10px', background: '#fee', color: '#c33', borderRadius: '4px', marginBottom: '20px' }}>
          {error}
        </div>
      )}

      <button
        className="button"
        onClick={handleReplay}
        disabled={loading || !targetUrl.trim()}
      >
        {loading ? 'Replaying...' : 'Replay Request'}
      </button>

      {result && (
        <div style={{ marginTop: '20px', padding: '15px', background: '#f8f9fa', borderRadius: '4px' }}>
          <h4 style={{ marginBottom: '10px' }}>
            Replay Result{' '}
            <span className={`badge ${result.success ? 'badge-success' : 'badge-error'}`}>
              {result.success ? 'Success' : 'Failed'}
            </span>
          </h4>
          {result.status_code && (
            <div style={{ marginBottom: '10px' }}>
              <strong>Status Code:</strong> {result.status_code}
            </div>
          )}
          {result.headers && Object.keys(result.headers).length > 0 && (
            <div style={{ marginBottom: '10px' }}>
              <strong>Response Headers:</strong>
              <textarea
                className="textarea"
                readOnly
                value={Object.entries(result.headers)
                  .map(([key, value]) => `${key}: ${value}`)
                  .join('\n')}
                style={{ minHeight: '100px', marginTop: '5px' }}
              />
            </div>
          )}
          {result.body && (
            <div>
              <strong>Response Body:</strong>
              <textarea
                className="textarea"
                readOnly
                value={result.body}
                style={{ minHeight: '150px', marginTop: '5px' }}
              />
            </div>
          )}
          {result.error && (
            <div style={{ padding: '10px', background: '#fee', color: '#c33', borderRadius: '4px', marginTop: '10px' }}>
              <strong>Error:</strong> {result.error}
            </div>
          )}
        </div>
      )}
    </div>
  )
}

export default ReplayForm

