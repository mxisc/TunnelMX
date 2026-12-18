package main

import "net/http"

var (
	packageSelectorVersion = digest(packageSelectorScript)[:12]
	packageSelectorBytes   = []byte(packageSelectorScript)
	packageSelectorGzip    = gzipBytes(packageSelectorBytes)
)

func servePackageSelector(w http.ResponseWriter, r *http.Request) {
	serveStaticAsset(w, r, "text/javascript; charset=utf-8", packageSelectorVersion, packageSelectorBytes, packageSelectorGzip)
}

const packageSelectorScript = pjaxScript + `
(() => {
  let lifecycle;
  let savedDeviceSearch = "";
  let savedDeviceFilter = "all";
  let savedAuditSearch = "";
  let savedAuditFilter = "all";
  let savedBuildVersion = "";
  let savedBuildTarget = "";

  function mount() {
    lifecycle?.abort();
    lifecycle = new AbortController();
    const { signal } = lifecycle;

    if (!document.body.classList.contains("app-body")) {
      savedDeviceSearch = "";
      savedDeviceFilter = "all";
      savedAuditSearch = "";
      savedAuditFilter = "all";
      savedBuildVersion = "";
      savedBuildTarget = "";
      return;
    }

    (() => {
      const error = document.querySelector("[data-panel-error]");
      if (!error) return;
      const section = error.dataset.panelError ? document.getElementById(error.dataset.panelError) : null;
      if (section) {
        const targetHash = "#" + section.id;
        document.body.dataset.pane = section.id;
        if (window.location.pathname !== "/" || window.location.search !== "" || window.location.hash !== targetHash) {
          window.history.replaceState(null, "", "/" + targetHash);
        }
      }
      error.focus({ preventScroll: true });
    })();

    (() => {
      const form = document.getElementById("package-build-form");
      if (!form) return;
      const system = form.elements.namedItem("version");
      const target = form.elements.namedItem("target");
      const allTargets = Array.from(target.options);

      if (savedBuildVersion && Array.from(system.options).some(opt => opt.value === savedBuildVersion)) {
        system.value = savedBuildVersion;
      }

      function syncTargets() {
        const selection = savedBuildTarget || target.value;
        const platform = system.value;
        const openwrt = platform === "24.10" || platform === "25.12";
        const available = allTargets.filter(option => openwrt
          ? option.dataset.packageKind === "openwrt"
          : option.dataset.packageKind === "desktop" && option.value.startsWith(platform + "-"));
        target.replaceChildren(...available);
        if (available.some(option => option.value === selection)) {
          target.value = selection;
        }
        savedBuildVersion = system.value;
        savedBuildTarget = target.value;
      }

      system.addEventListener("change", () => {
        savedBuildTarget = "";
        syncTargets();
      }, { signal });
      target.addEventListener("change", () => {
        savedBuildTarget = target.value;
      }, { signal });
      window.addEventListener("pageshow", syncTargets, { signal });
      syncTargets();
    })();

    (() => {
      const jobs = document.getElementById("package-jobs");
      const refreshForm = document.getElementById("package-refresh-form");
      if (!jobs || !refreshForm) return;

      let lastHTML;
      let timer;
      let running = false;
      let expired = false;
      let hasActiveJobs = false;
      let hasStaleJobs = false;
      const isPackagesPane = () => document.body.dataset.pane === "packages";

      function updateActiveJobs() {
        hasActiveJobs = jobs.querySelector("[data-build-pending]") !== null;
        hasStaleJobs = jobs.querySelector("[data-build-stale]") !== null;
      }

      function schedule() {
        if (!signal.aborted && !expired && !document.hidden && hasActiveJobs && isPackagesPane()) {
          timer = window.setTimeout(() => refresh(false), 10000);
        }
      }

      function goLogin() {
        if (window.tunnelMXNavigate) {
          window.tunnelMXNavigate("/", { mode: "replace" }).catch(() => window.location.assign("/"));
        } else {
          window.location.assign("/");
        }
      }

      async function refresh(manual = false) {
        window.clearTimeout(timer);
        if (signal.aborted || running) return;
        if (expired) {
          if (manual) goLogin();
          return;
        }
        if (!manual && document.hidden) return;
        running = true;
        if (manual) refreshForm.setAttribute("aria-busy", "true");
        try {
          const response = await fetch("/?fragment=package-jobs", { signal });
          if (signal.aborted) return;
          if (response.status === 401) {
            expired = true;
            if (manual) goLogin();
            return;
          }
          if (response.ok) {
            const html = await response.text();
            if (signal.aborted) return;
            if (lastHTML !== html) {
              jobs.innerHTML = html;
              lastHTML = html;
              updateActiveJobs();
            }
          }
        } catch {
          // Keep the last rendered list during temporary network errors.
        } finally {
          if (manual) refreshForm.removeAttribute("aria-busy");
          running = false;
          schedule();
        }
      }

      jobs.addEventListener("click", async event => {
        const button = event.target.closest("[data-copy-download]");
        if (!button) return;
        const link = button.parentElement.querySelector("[data-download-link]");
        if (!link) return;

        try {
          await navigator.clipboard.writeText(link.href);
          button.textContent = "已复制";
          window.setTimeout(() => { button.textContent = "复制链接"; }, 1500);
        } catch {
          window.prompt("复制下载链接", link.href);
        }
      }, { signal });

      refreshForm.addEventListener("submit", event => {
        event.preventDefault();
        refresh(true);
      }, { signal });
      signal.addEventListener("abort", () => window.clearTimeout(timer), { once: true });
      document.addEventListener("visibilitychange", () => {
        if (document.hidden || !isPackagesPane()) window.clearTimeout(timer);
        else if (hasStaleJobs || hasActiveJobs) refresh(false);
      }, { signal });
      window.addEventListener("hashchange", () => {
        if (!isPackagesPane()) {
          window.clearTimeout(timer);
          return;
        }
        if (hasStaleJobs) refresh(false);
        else if (hasActiveJobs) schedule();
      }, { signal });

      updateActiveJobs();
      if (isPackagesPane()) {
        if (hasStaleJobs) refresh(false);
        else schedule();
      }
    })();

    document.addEventListener("click", async event => {
      const copyBtn = event.target.closest("[data-copy-text]");
      if (!copyBtn) return;
      const text = copyBtn.dataset.copyText;
      if (!text) return;
      const orig = copyBtn.textContent;
      try {
        await navigator.clipboard.writeText(text);
        copyBtn.textContent = "已复制";
        window.setTimeout(() => { copyBtn.textContent = orig; }, 1500);
      } catch {
        window.prompt("复制内容", text);
      }
    }, { signal });

    window.addEventListener("hashchange", () => {
      const main = document.querySelector(".main");
      if (main) main.scrollTop = 0;
      window.scrollTo(0, 0);
    }, { signal });

    (() => {
      const renameDialog = document.getElementById("rename-dialog");
      const renameIdInput = document.getElementById("rename-device-id");
      const renameNameInput = document.getElementById("rename-device-name");
      const tcpDialog = document.getElementById("tcp-connect-dialog");
      const tcpHostEl = document.getElementById("tcp-dialog-host");
      const tcpTargetEl = document.getElementById("tcp-dialog-target");
      const tcpLocalEl = document.getElementById("tcp-dialog-local");
      const tcpCmdEl = document.getElementById("tcp-dialog-cmd");
      const tcpResetHost = document.getElementById("tcp-reset-host");
      const tcpCopyBtn = document.getElementById("tcp-copy-btn");
      document.addEventListener("click", event => {
        const tcpBtn = event.target.closest("[data-tcp-host]");
        if (tcpBtn && tcpDialog) {
          const host = tcpBtn.dataset.tcpHost || "";
          const target = tcpBtn.dataset.tcpTarget || "";
          const token = tcpBtn.dataset.tcpToken || "";
          const portMatch = target.match(/:(\d+)$/);
          const rawPort = portMatch ? parseInt(portMatch[1], 10) : 3389;
          const localPort = rawPort === 3389 ? 13389 : (rawPort < 1024 ? 10000 + rawPort : rawPort);
          const localAddr = "127.0.0.1:" + localPort;
          const cmd = "tunnelmx tcp -url https://" + host + " -listen " + localAddr + " -token " + token;
          if (tcpHostEl) tcpHostEl.textContent = host;
          if (tcpTargetEl) tcpTargetEl.textContent = target;
          if (tcpLocalEl) tcpLocalEl.textContent = localAddr;
          if (tcpCmdEl) tcpCmdEl.textContent = cmd;
          if (tcpResetHost) tcpResetHost.value = host;
          if (tcpCopyBtn) tcpCopyBtn.dataset.copyText = cmd;
          tcpDialog.showModal();
          return;
        }
        const renameBtn = event.target.closest("[data-rename-id]");
        if (renameBtn && renameDialog && renameIdInput && renameNameInput) {
          renameDialog.querySelector("[data-submit-error]")?.remove();
          renameIdInput.value = renameBtn.dataset.renameId || "";
          renameNameInput.value = renameBtn.dataset.renameName || "";
          renameDialog.showModal();
          renameNameInput.focus();
          renameNameInput.select();
          return;
        }
        const openBtn = event.target.closest("[data-open-dialog]");
        if (openBtn) {
          const dlg = document.getElementById(openBtn.dataset.openDialog);
          if (dlg?.showModal) dlg.showModal();
          return;
        }
        const closeBtn = event.target.closest("[data-close-dialog]");
        if (closeBtn) {
          const dlg = closeBtn.closest("dialog");
          if (dlg?.close) dlg.close();
          return;
        }
        if (event.target instanceof HTMLDialogElement) {
          event.target.close();
        }
      }, { signal });
    })();

    (() => {
      const searchInput = document.getElementById("device-search");
      const filterButtons = Array.from(document.querySelectorAll("[data-device-filter]"));
      const deviceRows = Array.from(document.querySelectorAll("[data-device-row]"));
      const emptyHint = document.getElementById("device-filter-empty");
      if (!deviceRows.length) return;

      if (searchInput && savedDeviceSearch) {
        searchInput.value = savedDeviceSearch;
      }
      if (!filterButtons.some(btn => (btn.dataset.deviceFilter || "all") === savedDeviceFilter)) {
        savedDeviceFilter = "all";
      }
      let activeFilter = savedDeviceFilter;
      for (const btn of filterButtons) {
        btn.classList.toggle("is-active", (btn.dataset.deviceFilter || "all") === activeFilter);
      }

      const applyDeviceFilter = () => {
        const q = (searchInput?.value || "").trim().toLowerCase();
        savedDeviceSearch = searchInput?.value || "";
        savedDeviceFilter = activeFilter;
        let visible = 0;
        for (const row of deviceRows) {
          const stateMatch = activeFilter === "all" || row.dataset.deviceState === activeFilter;
          const textMatch = !q || (row.dataset.deviceSearch || "").toLowerCase().includes(q);
          const show = stateMatch && textMatch;
          row.hidden = !show;
          if (show) visible++;
        }
        if (emptyHint) emptyHint.hidden = visible > 0;
      };

      searchInput?.addEventListener("input", applyDeviceFilter, { signal });
      for (const btn of filterButtons) {
        btn.addEventListener("click", () => {
          activeFilter = btn.dataset.deviceFilter || "all";
          for (const other of filterButtons) {
            other.classList.toggle("is-active", other === btn);
          }
          applyDeviceFilter();
        }, { signal });
      }
      applyDeviceFilter();
    })();

    (() => {
      const searchInput = document.getElementById("audit-search");
      const filterSelect = document.getElementById("audit-filter");
      const auditRows = Array.from(document.querySelectorAll("[data-audit-row]"));
      const emptyHint = document.getElementById("audit-filter-empty");
      if (!auditRows.length) return;

      if (searchInput && savedAuditSearch) {
        searchInput.value = savedAuditSearch;
      }
      if (filterSelect) {
        if (!Array.from(filterSelect.options).some(opt => opt.value === savedAuditFilter)) {
          savedAuditFilter = "all";
        }
        filterSelect.value = savedAuditFilter;
      }

      const applyAuditFilter = () => {
        const q = (searchInput?.value || "").trim().toLowerCase();
        const activeFilter = filterSelect ? filterSelect.value : "all";
        savedAuditSearch = searchInput?.value || "";
        savedAuditFilter = activeFilter;
        let visible = 0;
        for (const row of auditRows) {
          const catMatch =
            activeFilter === "all" ||
            (activeFilter === "warn" ? (row.dataset.auditLevel === "warn" || row.dataset.auditLevel === "error") : row.dataset.auditCat === activeFilter);
          const textMatch = !q || (row.dataset.auditSearch || "").toLowerCase().includes(q);
          const show = catMatch && textMatch;
          row.hidden = !show;
          if (show) visible++;
        }
        if (emptyHint) emptyHint.hidden = visible > 0;
      };

      searchInput?.addEventListener("input", applyAuditFilter, { signal });
      filterSelect?.addEventListener("change", applyAuditFilter, { signal });
      applyAuditFilter();
    })();

    (() => {
      const schemeSelect = document.getElementById("route-scheme");
      const targetInput = document.getElementById("route-target");
      if (!schemeSelect || !targetInput) return;
      const placeholders = {
        http: "192.168.1.10:5000",
        https: "192.168.1.10:443",
        tcp: "192.168.1.10:3389",
      };
      const syncPlaceholder = () => {
        targetInput.placeholder = placeholders[schemeSelect.value] || placeholders.http;
      };
      schemeSelect.addEventListener("change", syncPlaceholder, { signal });
      syncPlaceholder();
    })();
  }
  document.addEventListener("tunnelmx:page", mount);
  mount();
})();
`
