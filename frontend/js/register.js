const form = $("register-form");

const optional = [
  "state",
  "address",
  "emergency_contact_name",
  "emergency_contact_phone",
];

handleSubmit(form, async (v) => {
  if (v.password !== v.confirm_password) {
    throw new Error("Passwords do not match.");
  }

  const body = {
    first_name: v.first_name,
    last_name: v.last_name,
    email: v.email,
    phone: toE164(v.phone),
    password: v.password,
    date_of_birth: v.date_of_birth,
    sex: v.sex,
    nin: v.nin,
    accept_terms: v.accept_terms === "on",
  };

  optional.forEach((key) => {
    if (v[key]) body[key] = v[key];
  });

  if (body.emergency_contact_phone) {
    body.emergency_contact_phone = toE164(body.emergency_contact_phone);
  }

  await api("/auth/patients/register", {
    method: "POST",
    body: body,
  });

  location.href = "verify.html?email=" + encodeURIComponent(v.email);
});