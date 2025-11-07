import React from "react";
import Notifications from "./components/Notifications";
import "./App.css";

export default function App() {
  return (
    <div className="app-container">
      {/* Top bar */}
      <div className="notifications-wrapper">
        <Notifications />
      </div>
    </div>
  );
}