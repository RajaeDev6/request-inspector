import React, { useState } from 'react'

function CreateEndpoint({ onEndpointCreated }) {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState(null)

  const handleCreate = async () => {
    setLoading(true)
    setError(null)

    try {
      const response = await fetch('/api/endpoints', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({}),
      })

      if (!response.ok) {
        throw new Error('Failed to create endpoint')
      }

      const data = await response.json()
      const fullUrl = `${window.location.origin}/i/${data.endpoint_id}`
      onEndpointCreated(data.endpoint_id, fullUrl)
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="card">
      <h2>Create New Endpoint</h2>
      <p style={{ marginBottom: '20px', color: '#666' }}>
        Create a temporary endpoint to capture incoming HTTP requests
      </p>

      {error && (
        <div style={{ padding: '10px', background: '#fee', color: '#c33', borderRadius: '4px', marginBottom: '20px' }}>
          {error}
        </div>
      )}

      <button
        className="button"
        onClick={handleCreate}
        disabled={loading}
      >
        {loading ? 'Creating...' : 'Create Endpoint'}
      </button>
    </div>
  )
}

export default CreateEndpoint

