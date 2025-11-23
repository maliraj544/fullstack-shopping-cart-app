import { BrowserRouter, Routes, Route } from "react-router-dom";
import Login from "./Login";
import ItemsPage from "./ItemsPage";

function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/" element={<Login />} />
        <Route path="/items" element={<ItemsPage />} />
      </Routes>
    </BrowserRouter>
  );
}

export default App;
