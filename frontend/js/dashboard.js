const roles = {
  patient: "Patient",
  doctor: "Doctor",
  front_desk: "Front desk",
  hospital_admin: "Hospital admin",
  platform_admin: "Platform admin",
};

async function loadAccount() {
  if (!accessToken() && !(await tryRefresh())) {
    location.href = "login.html";
    return;
  }

  try {
    const me = await api("/auth/me", { auth: true });

    if (me.role === "platform_admin") {
      location.href = "admin.html";
      return;
    }

    const name = me.first_name + " " + me.last_name;

    $("greeting").textContent = name;
    $("name").textContent = name;
    $("email").textContent = me.user.email || "-";
    $("phone").textContent = me.user.phone || "-";
    $("role").textContent = roles[me.role] || me.role;
  } catch (err) {
    if (err.status === 401) {
      clearTokens();
      location.href = "login.html";
      return;
    }

    showMessage(friendly(err));
  }
}

$("logout").addEventListener("click", async () => {
  try {
    await api("/auth/logout", {
      method: "POST",
      auth: true,
      body: { refresh_token: refreshToken() },
    });
  } catch {
    
  }

  clearTokens();
  location.href = "index.html";
});

loadAccount();