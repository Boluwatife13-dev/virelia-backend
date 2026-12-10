function $(id) {
  return document.getElementById(id);
}

function showMessage(text, type = "error") {
  const box = $("alert");
  box.textContent = text;
  box.className = type;
  box.hidden = false;
}

function hideMessage() {
  $("alert").hidden = true;
}

function setLoading(button, loading) {
  if (loading) {
    button.dataset.label = button.textContent;
    button.textContent = "Please wait...";
  } else if (button.dataset.label) {
    button.textContent = button.dataset.label;
  }

  button.disabled = loading;
}

function formValues(form) {
  const values = {};

  new FormData(form).forEach((value, key) => {
    const isPassword = key.includes("password");
    values[key] = isPassword ? value : value.trim();
  });

  return values;
}

function param(name) {
  return new URLSearchParams(location.search).get(name);
}

function toE164(phone) {
  const p = phone.replace(/[\s-]/g, "");

  if (p.startsWith("+")) return p;
  if (p.startsWith("234")) return "+" + p;
  if (p.startsWith("0")) return "+234" + p.slice(1);

  return p;
}

function friendly(err) {
  if (err instanceof TypeError) {
    return "Can't reach the server. Check your connection and try again.";
  }

  return err.message;
}

function handleSubmit(form, action) {
  form.addEventListener("submit", async (event) => {
    event.preventDefault();
    hideMessage();

    const button = form.querySelector("button[type=submit]");
    setLoading(button, true);

    try {
      await action(formValues(form));
    } catch (err) {
      showMessage(friendly(err));
    } finally {
      setLoading(button, false);
    }
  });
}