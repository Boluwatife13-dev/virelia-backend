const form = $("forgot-form");

handleSubmit(form, async (v) => {
  await api("/auth/password/forgot", {
    method: "POST",
    body: { email: v.email },
  });

  location.href = "reset.html?email=" + encodeURIComponent(v.email);
});