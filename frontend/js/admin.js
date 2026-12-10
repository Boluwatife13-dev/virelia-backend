let facilities = [];
let filter = "pending";

const typeNames = {
  hospital: "Hospital",
  clinic: "Clinic",
  primary_health_centre: "Primary health centre",
};

function esc(text) {
  const div = document.createElement("div");
  div.textContent = text ?? "";
  return div.innerHTML;
}

function day(date) {
  return new Date(date).toLocaleDateString("en-GB", {
    day: "numeric",
    month: "short",
    year: "numeric",
  });
}

function isOpen(f) {
  return f.status === "pending" || f.status === "checked";
}

async function start() {
  if (!accessToken() && !(await tryRefresh())) {
    location.href = "staff-login.html";
    return;
  }

  try {
    const me = await api("/auth/me", { auth: true });

    if (me.role !== "platform_admin") {
      location.href = "dashboard.html";
      return;
    }

    $("admin-name").textContent = me.first_name;
    await load();
  } catch (err) {
    if (err.status === 401) {
      clearTokens();
      location.href = "staff-login.html";
      return;
    }

    showMessage(friendly(err));
  }
}

async function load() {
  const data = await api("/platform/facilities", { auth: true });
  facilities = data.facilities || [];
  render();
}

function render() {
  const count = (test) => facilities.filter(test).length;

  $("count-pending").textContent = count(isOpen);
  $("count-approved").textContent = count((f) => f.status === "approved");
  $("count-rejected").textContent = count((f) => f.status === "rejected");

  const shown = facilities.filter((f) => {
    if (filter === "all") return true;
    if (filter === "pending") return isOpen(f);
    return f.status === filter;
  });

  $("list").innerHTML = shown.length
    ? shown.map(card).join("")
    : `<p class="empty">No hospitals here yet.</p>`;
}

function card(f) {
  const actions = `
    <div class="actions">
      <button class="btn btn-primary" data-action="approve">Approve</button>
      <input placeholder="Reason, if you reject it">
      <button class="btn btn-danger" data-action="reject">Reject</button>
    </div>`;

  const reason = f.rejection_reason
    ? `<p class="reason">Reason: ${esc(f.rejection_reason)}</p>`
    : "";

  return `
    <article class="facility" data-id="${esc(f.id)}">
      <div class="head">
        <h3>${esc(f.name)}</h3>
        <span class="status ${esc(f.status)}">${esc(f.status)}</span>
      </div>

      <dl>
        <div><dt>Type</dt><dd>${esc(typeNames[f.type] || f.type)}</dd></div>
        <div><dt>State</dt><dd>${esc(f.state)}</dd></div>
        <div><dt>Applied</dt><dd>${day(f.created_at)}</dd></div>
        <div><dt>Licence</dt><dd>${esc(f.licence_number)}</dd></div>
        <div><dt>Licence expires</dt><dd>${day(f.licence_expires_at)}</dd></div>
        <div><dt>Address</dt><dd>${esc(f.address)}</dd></div>
        <div><dt>Facility email</dt><dd>${esc(f.email)}</dd></div>
        <div><dt>Facility phone</dt><dd>${esc(f.phone)}</dd></div>
        <div>
          <dt>Hospital admin</dt>
          <dd>${esc(f.admin_first_name)} ${esc(f.admin_last_name)}<br>${esc(f.admin_email)}</dd>
        </div>
      </dl>

      ${isOpen(f) ? actions : reason}
    </article>`;
}

$("tabs").addEventListener("click", (event) => {
  const button = event.target.closest("button");
  if (!button) return;

  document.querySelector(".tabs .active").classList.remove("active");
  button.classList.add("active");

  filter = button.dataset.filter;
  render();
});

$("list").addEventListener("click", async (event) => {
  const button = event.target.closest("button[data-action]");
  if (!button) return;

  const box = button.closest(".facility");
  const f = facilities.find((x) => x.id === box.dataset.id);
  const action = button.dataset.action;
  const reason = box.querySelector("input").value.trim();

  if (action === "reject" && !reason) {
    showMessage("Type a reason before rejecting " + f.name + ".");
    return;
  }

  hideMessage();
  setLoading(button, true);

  try {
    await api(`/platform/facilities/${f.id}/${action}`, {
      method: "POST",
      auth: true,
      body: action === "reject" ? { reason: reason } : undefined,
    });

    const done = action === "approve"
      ? `${f.name} approved. An invite was sent to ${f.admin_email}.`
      : `${f.name} rejected. The hospital has been emailed the reason.`;

    showMessage(done, "success");
    await load();
  } catch (err) {
    showMessage(friendly(err));
    setLoading(button, false);
  }
});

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

start();