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
	_, _ = w.Write([]byte(packageSelectorScript))
}

const packageSelectorScript = `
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
  window.addEventListener("pageshow", syncTargets);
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
    if (!expired && !document.hidden && hasActiveJobs) {
      timer = window.setTimeout(refresh, 10000);
    }
  }

  async function refresh() {
    window.clearTimeout(timer);
    if (expired || running || document.hidden) return;
    running = true;
    try {
      const response = await fetch("/?fragment=package-jobs");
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
  document.addEventListener("visibilitychange", () => {
    if (document.hidden) window.clearTimeout(timer);
    else if (hasActiveJobs) refresh();
  });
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
  });
  updateActiveJobs();
  schedule();
})();
`
