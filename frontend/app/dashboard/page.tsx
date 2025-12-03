"use client";

import { useEffect, useState } from "react";

export default function Dashboard() {
  const [message, setMessage] = useState("Loading...");

  useEffect(() => {
    fetch("http://localhost:8082/api/secure", {
      credentials: "include", // send cookies
    })
      .then(async (res) => {
        if (!res.ok) throw new Error("Unauthorized");
        return res.text();
      })
      .then(setMessage)
      .catch(() => setMessage("❌ Unauthorized"));
  }, []);

  return (
    <div style={{ padding: 40 }}>
      <h1>Dashboard</h1>
      <p>{message}</p>
    </div>
  );
}
