function toBytes(text) {
  let s = text.replace(/-/g, "+").replace(/_/g, "/");

  while (s.length % 4) s += "=";

  return Uint8Array.from(atob(s), (c) => c.charCodeAt(0));
}

function toText(buffer) {
  let s = "";

  new Uint8Array(buffer).forEach((b) => {
    s += String.fromCharCode(b);
  });

  return btoa(s)
    .replace(/\+/g, "-")
    .replace(/\//g, "_")
    .replace(/=+$/, "");
}

function fixIds(list) {
  return (list || []).map((c) => ({ ...c, id: toBytes(c.id) }));
}

async function keyLogin(challenge) {
  const headers = { "X-Challenge-Token": challenge };

  const options = await api("/auth/staff/key/begin", {
    method: "POST",
    headers: headers,
  });

  const pk = options.publicKey;
  pk.challenge = toBytes(pk.challenge);
  pk.allowCredentials = fixIds(pk.allowCredentials);

  const cred = await navigator.credentials.get({ publicKey: pk });
  const r = cred.response;

  return api("/auth/staff/key/finish", {
    method: "POST",
    headers: headers,
    body: {
      id: cred.id,
      rawId: toText(cred.rawId),
      type: cred.type,
      response: {
        clientDataJSON: toText(r.clientDataJSON),
        authenticatorData: toText(r.authenticatorData),
        signature: toText(r.signature),
        userHandle: r.userHandle ? toText(r.userHandle) : null,
      },
    },
  });
}


async function keySetup(challenge) {
  const headers = { "X-Challenge-Token": challenge };

  const options = await api("/auth/staff/key/setup/begin", {
    method: "POST",
    headers: headers,
  });

  const pk = options.publicKey;
  pk.challenge = toBytes(pk.challenge);
  pk.user.id = toBytes(pk.user.id);
  pk.excludeCredentials = fixIds(pk.excludeCredentials);

  const cred = await navigator.credentials.create({ publicKey: pk });
  const r = cred.response;

  return api("/auth/staff/key/setup/finish", {
    method: "POST",
    headers: headers,
    body: {
      id: cred.id,
      rawId: toText(cred.rawId),
      type: cred.type,
      response: {
        clientDataJSON: toText(r.clientDataJSON),
        attestationObject: toText(r.attestationObject),
      },
    },
  });
}