import React, { useState } from 'react'
import CreateEndpoint from './components/CreateEndpoint'
import LiveRequests from './components/LiveRequests'
import './App.css'

function App() {
  const [endpointId, setEndpointId] = useState(null)
  const [endpointUrl, setEndpointUrl] = useState(null)

  const handleEndpointCreated = (id, url) => {
    setEndpointId(id)
    setEndpointUrl(url)
  }

  return (
    <div className="container">
      <header className="header">
        <h1>Request Inspector</h1>
        <p>Capture, inspect, and replay HTTP requests</p>
      </header>

      {!endpointId ? (
        <CreateEndpoint onEndpointCreated={handleEndpointCreated} />
      ) : (
        <LiveRequests
          endpointId={endpointId}
          endpointUrl={endpointUrl}
          onReset={() => {
            setEndpointId(null)
            setEndpointUrl(null)
          }}
        />
      )}
    </div>
  )
}

export default App

