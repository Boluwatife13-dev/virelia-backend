const form = $("apply-form");

handleSubmit(form, async (v) => {
  v.phone = toE164(v.phone);

  await api("/facilities/apply", {
    method: "POST",
    body: v,
  });

  form.outerHTML = `
    <div class="done">
      <h3>Application received</h3>
      <p>
        We'll review ${v.name} and email ${v.admin_email}
        once it's approved.
      </p>
    </div>`;
});