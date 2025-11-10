import React from "react";
import Notifications from "./components/Notifications";
import Preferences from "./components/Preferences";
import "./App.css";

export default function App() {
  const userId = 1; // hardcoded for now — can be dynamic later

  return (
    <div className="app-container">
      <header className="top-bar">
        <div className="notifications-wrapper">
          <Notifications userId={userId} />
        </div>
      </header>

      <main className="main-content">
        <Preferences userId={userId} />
      </main>
    </div>
  );
}