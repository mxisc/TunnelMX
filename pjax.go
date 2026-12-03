package main

const pjaxScript = `
(() => {
  const headers = { "Accept": "text/html", "X-TunnelMX-PJAX": "1" };
  let submitting = false;
  let loadingPage;

  function showError(form, text) {
    let alert = form.querySelector("[data-submit-error]");
    if (!alert) {
      alert = document.createElement("div");
      alert.className = "alert";
      alert.setAttribute("role", "alert");
      alert.setAttribute("data-submit-error", "");
      alert.tabIndex = -1;
      form.prepend(alert);
    }
    alert.textContent = text;
    alert.focus();
  }

  async function readPage(response) {
    if (!response.headers.get("Content-Type")?.includes("text/html")) return null;
    return new DOMParser().parseFromString(await response.text(), "text/html");
  }

  function displayPage(page) {
    page.querySelectorAll("script").forEach(script => script.remove());
    document.title = page.title;
    if (document.body.classList.contains("app-body") && page.body.classList.contains("app-body")) {
      for (const selector of [".sidebar", ".topbar", ".overview-strip", "#rename-dialog", "#guide-dialog"]) {
        document.querySelector(selector).replaceWith(page.querySelector(selector));
      }
      // Keep fragment targets attached so the selected pane stays visible.
      for (const pane of document.querySelectorAll(".pane[id]")) {
        pane.replaceChildren(...page.getElementById(pane.id).childNodes);
      }
      document.querySelector("[data-panel-error]")?.remove();
      const error = page.querySelector("[data-panel-error]");
      if (error) document.querySelector(".overview-strip").after(error);
    } else {
      document.body.replaceWith(page.body);
    }
    document.dispatchEvent(new Event("tunnelmx:page"));
  }

  async function navigate(destination) {
    const url = new URL(destination, location.href);
    if (url.origin !== location.origin) {
      location.assign(url.href);
      return;
    }
    loadingPage?.abort();
    const controller = new AbortController();
    loadingPage = controller;
    const response = await fetch(url.href, { headers, redirect: "error", signal: controller.signal });
    const page = await readPage(response);
    if (controller.signal.aborted) return;
    if (!page) throw new Error("暂时无法加载页面");
    const previousHash = location.hash;
    if (url.pathname !== location.pathname || url.search !== location.search) {
      history.replaceState(null, "", url.pathname + url.search + previousHash);
    }
    displayPage(page);
    if (url.hash !== previousHash) location.replace(url.hash || "#");
  }

  async function submit(form, fields) {
    if (submitting) return;
    loadingPage?.abort();
    submitting = true;
    form.setAttribute("aria-busy", "true");
    form.querySelector("[data-submit-error]")?.remove();
    try {
      const response = await fetch(form.action, {
        method: "POST", headers, body: new URLSearchParams(fields), redirect: "error",
      });
      const destination = response.headers.get("X-TunnelMX-Location");
      if (destination) {
        await navigate(destination);
        return;
      }
      const page = await readPage(response);
      if (!page) throw new Error("暂时无法加载结果");
      const authPage = page.body.classList.contains("auth-body");
      if (response.ok || (document.body.classList.contains("app-body") && authPage)) {
        displayPage(page);
        if (authPage && location.hash) history.replaceState(null, "", location.pathname + location.search);
        return;
      }
      const error = page.querySelector("[data-panel-error] span, #login-error span, form ~ .alert span, .alert[role=alert] span, .simple-card p");
      for (const field of form.querySelectorAll("[data-password-name]")) {
        const fresh = Array.from(page.querySelectorAll("[data-password-name]"))
          .find(input => field.dataset.passwordName === input.dataset.passwordName);
        if (!fresh) continue;
        for (const attr of ["data-auth-nonce", "data-auth-salt", "data-legacy-password"]) {
          if (fresh.hasAttribute(attr)) field.setAttribute(attr, fresh.getAttribute(attr));
          else field.removeAttribute(attr);
        }
      }
      showError(form, error?.textContent.trim() || "操作未完成，请重试");
    } catch {
      showError(form, "暂时无法获取操作结果，请刷新确认后再试");
    } finally {
      form.removeAttribute("aria-busy");
      submitting = false;
    }
  }

  window.tunnelMXSubmit = submit;
  document.addEventListener("submit", event => {
    const form = event.target;
    if (event.defaultPrevented || form.method !== "post" || form.querySelector("[data-password-name]")) return;
    if (new URL(form.action).origin !== location.origin) return;
    event.preventDefault();
    submit(form, new FormData(form, event.submitter));
  });
  document.addEventListener("click", event => {
    const link = event.target.closest("a[data-pjax]");
    if (!link || event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    if (new URL(link.href).origin !== location.origin) return;
    event.preventDefault();
    if (!submitting) navigate(link.href).catch(error => {
      if (error.name !== "AbortError") location.assign(link.href);
    });
  });
})();
`
