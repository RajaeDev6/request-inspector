import React from 'react'

function RequestDetails({ request, onClose }) {
  const formatHeaders = (headers) => {
    if (!headers || Object.keys(headers).length === 0) {
      return 'No headers'
    }
    return Object.entries(headers)
      .map(([key, value]) => `${key}: ${value}`)
      .join('\n')
  }

  const formatQueryParams = (params) => {
    if (!params || Object.keys(params).length === 0) {
      return 'No query parameters'
    }
    return Object.entries(params)
      .map(([key, value]) => `${key}=${value}`)
      .join('\n')
  }

  const decodeBody = () => {
    if (!request.body_base64) {
      return 'No body'
    }
    try {
      const decoded = atob(request.body_base64)
      // Try to parse as JSON for pretty printing
      try {
        const json = JSON.parse(decoded)
        return JSON.stringify(json, null, 2)
      } catch {
        return decoded
      }
    } catch {
      return 'Error decoding body'
    }
  }

  return (
    <div className="card">
      <div style={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', marginBottom: '20px' }}>
        <h3>Request Details</h3>
        <button className="button" onClick={onClose} style={{ padding: '5px 15px' }}>
          Close
        </button>
      </div>

      <div style={{ marginBottom: '20px' }}>
        <div className="label">Method</div>
        <div style={{ padding: '10px', background: '#f8f9fa', borderRadius: '4px' }}>
          {request.method}
        </div>
      </div>

      <div style={{ marginBottom: '20px' }}>
        <div className="label">Remote IP</div>
        <div style={{ padding: '10px', background: '#f8f9fa', borderRadius: '4px' }}>
          {request.remote_ip}
        </div>
      </div>

      <div style={{ marginBottom: '20px' }}>
        <div className="label">Timestamp</div>
        <div style={{ padding: '10px', background: '#f8f9fa', borderRadius: '4px' }}>
          {new Date(request.created_at).toLocaleString()}
        </div>
      </div>

      <div style={{ marginBottom: '20px' }}>
        <div className="label">Query Parameters</div>
        <textarea
          className="textarea"
          readOnly
          value={formatQueryParams(request.query_params)}
          style={{ minHeight: '60px' }}
        />
      </div>

      <div style={{ marginBottom: '20px' }}>
        <div className="label">Headers</div>
        <textarea
          className="textarea"
          readOnly
          value={formatHeaders(request.headers)}
          style={{ minHeight: '150px' }}
        />
      </div>

      <div style={{ marginBottom: '20px' }}>
        <div className="label">Body</div>
        <textarea
          className="textarea"
          readOnly
          value={decodeBody()}
          style={{ minHeight: '200px' }}
        />
      </div>
    </div>
  )
}

export default RequestDetails

