"use client";

export default function HomePage() {
  return (
    <div style={{ padding: 40 }}>
      <h1>Welcome to WATCH 🔐</h1>
      <a href="http://localhost:8082/auth/login">
        <button>Login with Keycloak</button>
      </a>
    </div>
  );
}
