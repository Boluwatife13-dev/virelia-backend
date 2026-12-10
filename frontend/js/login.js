const form = $("login-form");

if (param("email")) {
  form.email.value = param("email");
}

if (param("verified")) {
  showMessage("Email verified. You can log in now.", "success");
}

if (param("reset")) {
  showMessage("Password changed. Log in with your new password.", "success");
}

handleSubmit(form, async (v) => {
  const data = await api("/auth/patients/login", {
    method: "POST",
    body: { email: v.email, password: v.password },
  });

  saveTokens(data);
  location.href = "dashboard.html";
});