const staffForm = $("staff-form");
const codeForm = $("code-form");
let challengeToken = "";

if (param("invited")) {
  showMessage("Account ready. Log in to set up your authenticator app.", "success");
}

handleSubmit(staffForm, async (v) => {
  const data = await api("/auth/staff/login", {
    method: "POST",
    body: { email: v.email, password: v.password },
  });

  challengeToken = data.challenge_token;

  if (data.use_security_key) {
    await useSecurityKey(data.has_key);
    return;
  }

  staffForm.hidden = true;
  codeForm.hidden = false;

  if (data.setup_required) {
    showSetup(data.totp_link);
  }

  codeForm.code.focus();
});

handleSubmit(codeForm, async (v) => {
  const data = await api("/auth/staff/verify-2fa", {
    method: "POST",
    body: { challenge_token: challengeToken, code: v.code },
  });

  saveTokens(data);
  location.href = "dashboard.html";
});


async function useSecurityKey(hasKey) {
  if (location.hostname !== "localhost") {
    throw new Error("Security keys need http://localhost:5500. Open the page there.");
  }

  showMessage("Touch your security key or use Windows Hello...", "success");

  const tokens = hasKey
    ? await keyLogin(challengeToken)
    : await keySetup(challengeToken);

  saveTokens(tokens);
  location.href = "admin.html";
}

function showSetup(link) {
  $("setup").hidden = false;

  new QRCode($("qr"), { text: link, width: 180, height: 180 });

  const secret = new URL(link).searchParams.get("secret");
  $("secret").textContent = secret;
}