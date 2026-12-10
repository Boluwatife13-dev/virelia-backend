const form = $("verify-form");
const resendButton = $("resend");
const email = param("email");

if (email) {
  form.email.value = email;
  showMessage("We sent a 6-digit code to " + email + ".", "success");
}

handleSubmit(form, async (v) => {
  await api("/auth/patients/verify-email", {
    method: "POST",
    body: { email: v.email, code: v.code },
  });

  location.href =
    "login.html?verified=1&email=" + encodeURIComponent(v.email);
});

resendButton.addEventListener("click", async () => {
  const address = form.email.value.trim();

  if (!address) {
    showMessage("Enter your email first.");
    return;
  }

  setLoading(resendButton, true);

  try {
    await api("/auth/patients/resend-code", {
      method: "POST",
      body: { email: address },
    });

    showMessage("If this account needs verifying, a new code is on its way.", "success");
  } catch (err) {
    showMessage(friendly(err));
  } finally {
    setLoading(resendButton, false);
  }
});