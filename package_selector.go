package main

import "net/http"

func servePackageSelector(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(packageSelectorScript))
}

const packageSelectorScript = pjaxScript + `
(() => {
  let lifecycle;
  function mount() {
    lifecycle?.abort();
    lifecycle = new AbortController();
    const { signal } = lifecycle;
      (() => {
        const error = document.querySelector("[data-panel-error]");
        if (!error) return;
        const section = document.getElementById(error.dataset.panelError);
        if (section) {
          window.history.replaceState(null, "", "/");
          window.location.replace("/#" + section.id);
        }
        error.focus({ preventScroll: true });
      })();

      (() => {
        const form = document.getElementById("package-build-form");
        if (!form) return;
        const system = form.elements.namedItem("version");
        const target = form.elements.namedItem("target");
        const allTargets = Array.from(target.options);

        function syncTargets() {
          const selection = target.value;
          const platform = system.value;
          const openwrt = platform === "24.10" || platform === "25.12";
          const available = allTargets.filter(option => openwrt
            ? option.dataset.packageKind === "openwrt"
            : option.dataset.packageKind === "desktop" && option.value.startsWith(platform + "-"));
          target.replaceChildren(...available);
          if (available.some(option => option.value === selection)) target.value = selection;
        }

        system.addEventListener("change", syncTargets);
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

        function updateActiveJobs() {
          hasActiveJobs = jobs.querySelector("[data-build-pending]") !== null;
        }

        function schedule() {
          if (!signal.aborted && !expired && !document.hidden && hasActiveJobs) {
            timer = window.setTimeout(refresh, 10000);
          }
        }

        async function refresh() {
          window.clearTimeout(timer);
          if (expired || running || document.hidden) return;
          running = true;
          try {
            const response = await fetch("/?fragment=package-jobs", { signal });
            if (response.status === 401) {
              expired = true;
            } else if (response.ok) {
              const html = await response.text();
              if (lastHTML !== html) {
                jobs.innerHTML = html;
                lastHTML = html;
                updateActiveJobs();
              }
            }
          } catch {
            // Keep the last rendered list during temporary network errors.
          } finally {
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
        });

        refreshForm.addEventListener("submit", event => {
          if (expired) return;
          event.preventDefault();
          refresh();
        });
        signal.addEventListener("abort", () => window.clearTimeout(timer), { once: true });
        document.addEventListener("visibilitychange", () => {
          if (document.hidden) window.clearTimeout(timer);
          else if (hasActiveJobs) refresh();
        }, { signal });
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

        const renameDialog = document.getElementById("rename-dialog");
        const renameIdInput = document.getElementById("rename-device-id");
        const renameNameInput = document.getElementById("rename-device-name");
        document.addEventListener("click", event => {
          const renameBtn = event.target.closest("[data-rename-id]");
          if (renameBtn && renameDialog && renameIdInput && renameNameInput) {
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

        const searchInput = document.getElementById("device-search");
        const filterButtons = Array.from(document.querySelectorAll("[data-device-filter]"));
        const deviceRows = Array.from(document.querySelectorAll("[data-device-row]"));
        const emptyHint = document.getElementById("device-filter-empty");
        if (deviceRows.length) {
          let activeFilter = "all";
          const applyDeviceFilter = () => {
            const q = (searchInput?.value || "").trim().toLowerCase();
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
          searchInput?.addEventListener("input", applyDeviceFilter);
          for (const btn of filterButtons) {
            btn.addEventListener("click", () => {
              activeFilter = btn.dataset.deviceFilter || "all";
              for (const other of filterButtons) {
                other.classList.toggle("is-active", other === btn);
              }
              applyDeviceFilter();
            });
          }
        }

        updateActiveJobs();
        schedule();
      })();
  }
  document.addEventListener("tunnelmx:page", mount);
  mount();
})();
`
