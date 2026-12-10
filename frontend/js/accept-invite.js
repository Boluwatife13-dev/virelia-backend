const form = $("invite-form");
const token = param("token");

if (!token) {
  showMessage("This invite link is incomplete. Open the link from your email again.");
  form.querySelector("button").disabled = true;
}

handleSubmit(form, async (v) => {
  if (v.password !== v.confirm_password) {
    throw new Error("Passwords do not match.");
  }

  await api("/staff/invites/accept", {
    method: "POST",
    body: {
      token: token,
      phone: toE164(v.phone),
      password: v.password,
    },
  });

  location.href = "staff-login.html?invited=1";
});