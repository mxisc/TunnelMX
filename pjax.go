package main

import "net/http"

const paneScript = `(() => {
  if (document.body.dataset.pane) return;
  const panes = new Set(["devices", "routes", "packages", "pipeline", "hot-update", "guest-auth", "password"]);
  const id = location.hash.replace(/^#/, "");
  document.body.dataset.pane = panes.has(id) ? id : "devices";
})();
`

var paneScriptVersion = digest(paneScript)[:12]

func servePaneScript(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	etag := `"` + paneScriptVersion + `"`
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("ETag", etag)
	if r.URL.Query().Get("v") == paneScriptVersion {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "public, max-age=300, must-revalidate")
	}
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write([]byte(paneScript))
}

const pjaxScript = `
(() => {
  const headers = { "Accept": "text/html", "X-TunnelMX-PJAX": "1" };
  const getAttr = Element.prototype.getAttribute;
  let submitting = false;
  let loadingPage = null;
  let currentPath = location.pathname + location.search;

  function formAttr(form, submitter, submitterAttr, formAttrName) {
    const subVal = submitter && typeof submitter.getAttribute === "function"
      ? submitter.getAttribute(submitterAttr)
      : null;
    if (subVal !== null) return subVal;
    return getAttr.call(form, formAttrName);
  }

  function formActionURL(form, submitter) {
    const raw = formAttr(form, submitter, "formaction", "action");
    try {
      return new URL(raw || location.href, location.href);
    } catch {
      return null;
    }
  }

  function formMethod(form, submitter) {
    return (formAttr(form, submitter, "formmethod", "method") || "get").toLowerCase();
  }

  function formTarget(form, submitter) {
    return (formAttr(form, submitter, "formtarget", "target") || "").toLowerCase();
  }

  function formEnctype(form, submitter) {
    return (formAttr(form, submitter, "formenctype", "enctype") || "").toLowerCase();
  }

  function hardNavigate(url) {
    if (url.origin === location.origin && url.pathname === location.pathname && url.search === location.search) {
      if (url.hash !== location.hash) {
        location.replace(url.hash || "#");
      }
      location.reload();
      return;
    }
    location.assign(url.href);
  }

  function closeDialogs(root) {
    if (!root) return;
    for (const dlg of root.querySelectorAll("dialog[open]")) {
      if (typeof dlg.close === "function") dlg.close();
      else dlg.removeAttribute("open");
    }
  }

  function extractError(page) {
    for (const selector of [
      "[data-panel-error] span",
      "#login-error span",
      ".auth-form > .alert[role=alert] span",
      ".alert[role=alert] span",
      ".simple-card p",
    ]) {
      const el = page.querySelector(selector);
      const text = el?.textContent?.trim();
      if (text) return text;
    }
    return "";
  }

  function showError(form, text, serverPanelError) {
    const dialog = form.closest("dialog");
    if (dialog) {
      const container = dialog.querySelector(".modal-body") || form;
      let alert = dialog.querySelector("[data-submit-error]");
      if (!alert) {
        alert = document.createElement("div");
        alert.className = "alert";
        alert.setAttribute("role", "alert");
        alert.setAttribute("data-submit-error", "");
        alert.tabIndex = -1;
        container.prepend(alert);
      }
      alert.textContent = text;
      alert.focus();
      return;
    }

    if (document.body.classList.contains("app-body")) {
      document.querySelectorAll("[data-panel-error], [data-submit-error]").forEach(el => el.remove());
      let alert = null;
      if (serverPanelError) {
        alert = document.adoptNode(serverPanelError);
      } else {
        alert = document.createElement("div");
        alert.className = "alert mb";
        alert.setAttribute("role", "alert");
        alert.setAttribute("data-panel-error", "");
        alert.tabIndex = -1;
        const span = document.createElement("span");
        span.textContent = text;
        alert.append(span);
      }
      const strip = document.querySelector(".overview-strip");
      if (strip) {
        strip.after(alert);
      } else {
        (document.querySelector(".content") || document.body).prepend(alert);
      }
      alert.focus({ preventScroll: true });
      alert.scrollIntoView?.({ block: "nearest" });
      return;
    }

    const authForm = form.closest(".auth-form");
    if (authForm) {
      authForm.querySelectorAll("#login-error, .auth-form > .alert, [data-submit-error]").forEach(el => el.remove());
    } else {
      form.querySelector("[data-submit-error]")?.remove();
    }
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

  function resolvePane(hash, root = document) {
    const id = (hash || "").replace(/^#/, "");
    if (id) {
      const el = root.getElementById(id);
      if (el?.classList?.contains("pane")) return id;
    }
    return "devices";
  }

  function syncActivePane(hash = location.hash) {
    if (document.body?.classList?.contains("app-body")) {
      document.body.dataset.pane = resolvePane(hash, document);
    }
  }

  function displayPage(page, targetHash) {
    if (!page?.body) return;
    page.querySelectorAll("script").forEach(script => script.remove());
    document.title = page.title;
    const nextHash = targetHash !== undefined ? targetHash : location.hash;

    const inPlaceSelectors = [".sidebar", ".topbar", ".overview-strip", "#rename-dialog", "#guide-dialog"];
    const canPatchPanel =
      document.body.classList.contains("app-body") &&
      page.body.classList.contains("app-body") &&
      inPlaceSelectors.every(sel => document.querySelector(sel) && page.querySelector(sel)) &&
      Array.from(document.querySelectorAll(".pane[id]")).every(pane => page.getElementById(pane.id));

    if (canPatchPanel) {
      const prevPane = document.body.dataset.pane;
      const nextPane = resolvePane(nextHash, page);
      document.body.dataset.pane = nextPane;

      const sidebar = document.querySelector(".sidebar");
      const sidebarScroll = sidebar ? sidebar.scrollTop : 0;
      const archiveOpen = Boolean(document.querySelector(".archive-drawer")?.open);
      const openProviders = new Set(
        Array.from(document.querySelectorAll(".provider-card details.provider[open] input[name='provider']"))
          .map(input => input.value)
          .filter(Boolean)
      );

      closeDialogs(document.body);
      for (const selector of inPlaceSelectors) {
        document.querySelector(selector).replaceWith(page.querySelector(selector));
      }
      // Keep fragment targets attached so the selected pane stays visible.
      for (const pane of document.querySelectorAll(".pane[id]")) {
        pane.replaceChildren(...page.getElementById(pane.id).childNodes);
      }
      document.querySelector("[data-panel-error]")?.remove();
      const error = page.querySelector("[data-panel-error]");
      if (error) document.querySelector(".overview-strip").after(error);

      const nextSidebar = document.querySelector(".sidebar");
      if (nextSidebar) nextSidebar.scrollTop = sidebarScroll;
      const nextArchive = document.querySelector(".archive-drawer");
      if (nextArchive) nextArchive.open = archiveOpen;
      if (openProviders.size) {
        for (const details of document.querySelectorAll(".provider-card details.provider")) {
          const providerInput = details.querySelector("input[name='provider']");
          if (providerInput && openProviders.has(providerInput.value)) {
            details.open = true;
          }
        }
      }
      if (prevPane && prevPane !== nextPane) {
        const main = document.querySelector(".main");
        if (main) main.scrollTop = 0;
        window.scrollTo(0, 0);
      }
    } else {
      closeDialogs(document.body);
      if (page.body.classList.contains("app-body")) {
        page.body.dataset.pane = resolvePane(nextHash, page);
      }
      document.body.replaceWith(page.body);
      window.scrollTo(0, 0);
    }
    document.dispatchEvent(new Event("tunnelmx:page"));
  }

  function applyURL(url, mode) {
    if (mode !== "none") {
      const nextURL = url.pathname + url.search + url.hash;
      const curURL = location.pathname + location.search + location.hash;
      if (mode === "push" && nextURL !== curURL) {
        history.pushState(null, "", nextURL);
      } else if (mode === "replace" && (nextURL !== curURL || location.href.endsWith("#"))) {
        history.replaceState(null, "", nextURL);
      }
    }
    currentPath = location.pathname + location.search;
  }

  async function navigate(destination, options = {}) {
    const { mode = "replace", hops = 0 } = options;
    const url = new URL(destination, location.href);
    if (url.origin !== location.origin) {
      location.assign(url.href);
      return true;
    }
    loadingPage?.abort();
    const controller = new AbortController();
    loadingPage = controller;
    try {
      const response = await fetch(url.href, { headers, redirect: "error", signal: controller.signal });
      const redirectTo = response.headers.get("X-TunnelMX-Location");
      if (redirectTo) {
        if (hops >= 5) throw new Error("页面跳转次数过多");
        return await navigate(redirectTo, { mode, hops: hops + 1 });
      }
      const page = await readPage(response);
      if (controller.signal.aborted) return false;
      if (!page) throw new Error("暂时无法加载页面");
      applyURL(url, mode);
      displayPage(page, url.hash);
      return false;
    } finally {
      if (loadingPage === controller) loadingPage = null;
    }
  }

  async function submit(form, fields, submitter) {
    if (submitting) return;
    const actionURL = formActionURL(form, submitter);
    if (!actionURL || actionURL.origin !== location.origin) {
      showError(form, "无法提交到无效的目标地址");
      return;
    }
    loadingPage?.abort();
    submitting = true;
    let leaving = false;
    form.setAttribute("aria-busy", "true");
    form.closest("dialog")?.querySelector("[data-submit-error]")?.remove();
    form.querySelector("[data-submit-error]")?.remove();
    if (document.body.classList.contains("app-body") && !form.closest("dialog")) {
      document.querySelector("[data-panel-error]")?.remove();
    }
    try {
      const response = await fetch(actionURL.href, {
        method: "POST", headers, body: new URLSearchParams(fields), redirect: "error",
      });
      const destination = response.headers.get("X-TunnelMX-Location");
      if (destination) {
        try {
          leaving = await navigate(destination, { mode: "replace" });
        } catch (navErr) {
          if (navErr?.name !== "AbortError") {
            let fallbackURL = null;
            try {
              fallbackURL = new URL(destination, location.href);
            } catch {
              // Ignore invalid destination URL; report generic error below.
            }
            if (fallbackURL) {
              leaving = true;
              hardNavigate(fallbackURL);
              return;
            }
          }
          throw navErr;
        }
        return;
      }
      const page = await readPage(response);
      if (!page) throw new Error("暂时无法加载结果");
      const wasApp = document.body.classList.contains("app-body");
      const authPage = page.body.classList.contains("auth-body");
      if (response.ok || (wasApp && authPage)) {
        displayPage(page);
        if (authPage) {
          const cleanPath = wasApp && location.pathname === "/" ? "/" : location.pathname + location.search;
          if (location.hash || (wasApp && location.pathname === "/" && location.search !== "") || location.href.endsWith("#")) {
            history.replaceState(null, "", cleanPath);
          }
          currentPath = location.pathname + location.search;
        }
        return;
      }
      const errorText = extractError(page);
      const freshScope = (form.dataset.passwordForm && page.querySelector('[data-password-form="' + form.dataset.passwordForm + '"]')) || page;
      for (const field of form.querySelectorAll("[data-password-name]")) {
        const fresh = Array.from(freshScope.querySelectorAll("[data-password-name]"))
          .find(input => field.dataset.passwordName === input.dataset.passwordName);
        if (!fresh) continue;
        for (const attr of ["data-auth-nonce", "data-auth-salt", "data-legacy-password"]) {
          if (fresh.hasAttribute(attr)) field.setAttribute(attr, fresh.getAttribute(attr));
          else field.removeAttribute(attr);
        }
      }
      showError(form, errorText || "操作未完成，请重试", page.querySelector("[data-panel-error]"));
    } catch {
      showError(form, "暂时无法获取操作结果，请刷新确认后再试");
    } finally {
      if (!leaving) {
        form.removeAttribute("aria-busy");
        submitting = false;
      }
    }
  }

  window.tunnelMXSubmit = submit;
  window.tunnelMXNavigate = navigate;

  window.addEventListener("hashchange", () => syncActivePane(location.hash));

  window.addEventListener("popstate", () => {
    syncActivePane(location.hash);
    if (location.pathname + location.search === currentPath) return;
    navigate(location.href, { mode: "none" }).catch(error => {
      if (error?.name !== "AbortError") location.reload();
    });
  });

  syncActivePane(location.hash);

  window.addEventListener("pageshow", () => {
    submitting = false;
    document.querySelectorAll("[aria-busy='true']").forEach(el => el.removeAttribute("aria-busy"));
  });

  document.addEventListener("submit", event => {
    const form = event.target;
    if (!(form instanceof HTMLFormElement) || event.defaultPrevented) return;
    if (formMethod(form, event.submitter) !== "post") return;
    const target = formTarget(form, event.submitter);
    if (target && target !== "_self") return;
    if (formEnctype(form, event.submitter) === "multipart/form-data") return;
    if (form.querySelector("[data-password-name]")) return;
    const actionURL = formActionURL(form, event.submitter);
    if (!actionURL || actionURL.origin !== location.origin) return;
    event.preventDefault();
    submit(form, new FormData(form, event.submitter), event.submitter);
  });

  document.addEventListener("click", event => {
    const link = event.target.closest("a[data-pjax]");
    if (!link || event.defaultPrevented || event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey) return;
    if (!link.hasAttribute("href") || link.hasAttribute("download")) return;
    const target = (link.getAttribute("target") || "").toLowerCase();
    if (target && target !== "_self") return;
    let url = null;
    try {
      url = new URL(link.href, location.href);
    } catch {
      return;
    }
    if (url.origin !== location.origin) return;
    event.preventDefault();
    if (submitting) return;
    link.setAttribute("aria-busy", "true");
    navigate(url.href, { mode: "push" })
      .catch(error => {
        if (error?.name !== "AbortError") hardNavigate(url);
      })
      .finally(() => {
        link.removeAttribute("aria-busy");
      });
  });
})();
`
