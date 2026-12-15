const API = ["localhost", "127.0.0.1"].includes(location.hostname)
  ? "http://localhost:8081/api/v1"
  : "https://virelia-backend-4cn7.onrender.com/api/v1";

function saveTokens(data) {
  sessionStorage.setItem("access", data.access_token);
  localStorage.setItem("refresh", data.refresh_token);
}

function accessToken() {
  return sessionStorage.getItem("access");
}

function refreshToken() {
  return localStorage.getItem("refresh");
}

function clearTokens() {
  sessionStorage.removeItem("access");
  localStorage.removeItem("refresh");
}

async function send(path, options = {}) {
  const headers = { "Content-Type": "application/json" };

  if (options.auth && accessToken()) {
    headers.Authorization = "Bearer " + accessToken();
  }

  Object.assign(headers, options.headers || {});

  const res = await fetch(API + path, {
    method: options.method || "GET",
    headers: headers,
    body: options.body ? JSON.stringify(options.body) : undefined,
  });

  const data = await res.json().catch(() => ({}));

  if (!res.ok) {
    const err = new Error(data.error || "Something went wrong");
    err.status = res.status;
    throw err;
  }

  return data;
}

async function tryRefresh() {
  if (!refreshToken()) return false;

  try {
    const data = await send("/auth/refresh", {
      method: "POST",
      body: { refresh_token: refreshToken() },
    });

    saveTokens(data);
    return true;
  } catch {
    clearTokens();
    return false;
  }
}

async function api(path, options = {}) {
  try {
    return await send(path, options);
  } catch (err) {
    const expired = options.auth && err.status === 401;

    if (expired && (await tryRefresh())) {
      return send(path, options);
    }

    throw err;
  }
}