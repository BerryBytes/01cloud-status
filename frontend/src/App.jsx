import { Route, Routes } from "react-router-dom"

import HealthStatus from './components/Homepage'
import HistoryPage from "./components/History"

function App() {

  return (
    <>
      <Routes>
        {/* <Route path="/" element={<ApiPage />} /> */}
        <Route path="/" element={<HealthStatus />} />
        <Route path="/history" element={<HistoryPage />} />
      </Routes>
    </>
  )
}

export default App
