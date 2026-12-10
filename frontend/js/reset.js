const form = $("reset-form");
const email = param("email");

if (email) {
  form.email.value = email;
  showMessage("If that email has an account, a code is on its way.", "success");
}

handleSubmit(form, async (v) => {
  if (v.password !== v.confirm_password) {
    throw new Error("Passwords do not match.");
  }

  await api("/auth/password/reset", {
    method: "POST",
    body: {
      email: v.email,
      code: v.code,
      password: v.password,
    },
  });

  location.href =
    "login.html?reset=1&email=" + encodeURIComponent(v.email);
});