package main

import "net/http"

var (
	passwordScriptVersion = digest(passwordScript)[:12]
	passwordScriptBytes   = []byte(passwordScript)
	passwordScriptGzip    = gzipBytes(passwordScriptBytes)
)

func servePasswordScript(w http.ResponseWriter, r *http.Request) {
	serveStaticAsset(w, r, "text/javascript; charset=utf-8", passwordScriptVersion, passwordScriptBytes, passwordScriptGzip)
}

const passwordScript = `
(() => {
  const encoder = new TextEncoder();
  const toHex = buffer => Array.from(new Uint8Array(buffer), b => b.toString(16).padStart(2, "0")).join("");

  async function deriveProof(passwordBytes, salt, nonce) {
    const shaHex = toHex(await crypto.subtle.digest("SHA-256", passwordBytes));
    const baseKey = await crypto.subtle.importKey("raw", encoder.encode(shaHex), "PBKDF2", false, ["deriveBits"]);
    const bits = await crypto.subtle.deriveBits(
      { name: "PBKDF2", salt: encoder.encode(salt), iterations: 600000, hash: "SHA-256" },
      baseKey,
      256
    );
    const verifierHex = toHex(bits);
    const hmacKey = await crypto.subtle.importKey(
      "raw",
      encoder.encode(verifierHex),
      { name: "HMAC", hash: "SHA-256" },
      false,
      ["sign"]
    );
    const sig = await crypto.subtle.sign("HMAC", hmacKey, encoder.encode(nonce));
    return "proof:" + nonce + ":" + toHex(sig);
  }

  const initialized = new WeakMap();
  function mount() {
    for (const form of document.forms) {
      if (initialized.has(form)) continue;
      const fields = Array.from(form.querySelectorAll("[data-password-name]"));
      if (!fields.length) continue;
      let busy = false;

      const clearGenerated = () => {
        for (const el of form.querySelectorAll("input[data-generated-password]")) {
          el.remove();
        }
        form.removeAttribute("aria-busy");
        busy = false;
      };



      initialized.set(form, clearGenerated);
      for (const field of fields) {
        field.addEventListener("input", () => field.setCustomValidity(""));
      }

      form.addEventListener("submit", async event => {
        event.preventDefault();
        if (busy) return;
        busy = true;
        form.setAttribute("aria-busy", "true");
        form.querySelector("[data-submit-error]")?.remove();
        for (const el of form.querySelectorAll("input[data-generated-password]")) {
          el.remove();
        }

        let active = fields[0];
        const submitted = [];
        const values = new Map();
        const optional = form.hasAttribute("data-password-optional");

        try {
          const allEmpty = optional && fields.every(f => f.value === "");
          if (!allEmpty) {
            for (const field of fields) {
              active = field;
              if (optional && field.value === "") {
                throw new Error("修改密码时请完整填写当前密码与新密码");
              }
              const bytes = encoder.encode(field.value);
              if (field.hasAttribute("data-new-password") && (bytes.length < 10 || bytes.length > 32)) {
                throw new Error("密码需为 10–32 字节");
              }
              values.set(field.dataset.passwordName, field);
            }

            const newField = values.get("new_password");
            const confirmField = values.get("confirm_password");
            if (newField && confirmField && newField.value !== confirmField.value) {
              active = confirmField;
              throw new Error("两次输入的新密码需一致");
            }

            for (const field of fields) {
              active = field;
              const bytes = encoder.encode(field.value);
              let value = field.value;
              if (!field.hasAttribute("data-legacy-password")) {
                if (!globalThis.crypto?.subtle) {
                  throw new Error("请通过 HTTPS 或本机回环地址打开此页面");
                }
                const salt = field.dataset.authSalt;
                const nonce = field.dataset.authNonce;
                if (salt && nonce) {
                  value = await deriveProof(bytes, salt, nonce);
                } else {
                  value = "sha256:" + toHex(await crypto.subtle.digest("SHA-256", bytes));
                }
              }
              submitted.push([field.dataset.passwordName, value]);
            }
          }

          if (window.tunnelMXSubmit && form.enctype !== "multipart/form-data" && !form.hasAttribute("data-no-pjax")) {
            const data = new FormData(form, event.submitter);
            for (const [name, value] of submitted) data.set(name, value);
            try {
              await window.tunnelMXSubmit(form, data, event.submitter);
            } finally {
              clearGenerated();
            }
            return;
          }

          if (event.submitter?.name) {
            submitted.push([event.submitter.name, event.submitter.value]);
          }
          for (const [name, value] of submitted) {
            const hidden = document.createElement("input");
            hidden.type = "hidden";
            hidden.name = name;
            hidden.value = value;
            hidden.setAttribute("data-generated-password", "1");
            form.append(hidden);
          }
          HTMLFormElement.prototype.submit.call(form);
        } catch (error) {
          active.setCustomValidity(error.message);
          active.reportValidity();
          form.removeAttribute("aria-busy");
          busy = false;
        }
      });
    }
  }
  window.addEventListener("pageshow", () => {
    for (const form of document.forms) initialized.get(form)?.();
  });
  document.addEventListener("tunnelmx:page", mount);
  mount();
})();
`
