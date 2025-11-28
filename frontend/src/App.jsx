import React from "react";
import Notifications from "./components/Notifications";
import "./App.css";

export default function App() {
  const pathParts = window.location.pathname.split("/").filter(Boolean);
  const userId = pathParts.length > 0 ? parseInt(pathParts[0], 10) : 1;

  return (
    <div className="app-container">
      <header className="top-bar">
        <div className="notifications-wrapper">
          <Notifications userId={userId} />
        </div>
      </header>
    </div>
  );
}