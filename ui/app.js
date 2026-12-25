const state = {
  drives: [],
  selected: null,
  fs: "exFAT",
  quick: true,
  autoSelect: true,
  labelOk: true,
  busy: false,
  status: { demo: false, admin: true, canReset: true },
  poll: null,
  refreshInFlight: false,
};

const $ = (id) => document.getElementById(id);

function formatSize(bytes) {
  if (!bytes) return "0 B";
  const gb = bytes / 1e9;
  if (gb >= 1) return `${gb.toFixed(gb >= 10 ? 0 : 1)} GB`;
  return `${(bytes / 1e6).toFixed(0)} MB`;
}

function lettersOf(drive) {
  const letters = (drive.driveLetters || []).filter(Boolean).map((l) => `${l}:`);
  return letters.length ? letters.join(" ") : "No letter";
}

function partitionSummary(drive) {
  const parts = drive.partitions || [];
  if (!parts.length) return "No partitions";
  return parts
    .map((p) => {
      const fs = p.fileSystem || p.type || "Unknown";
      const letter = p.letter ? ` ${p.letter}:` : "";
      return `${fs}${letter}`;
    })
    .join(" · ");
}

async function api(path, options) {
  const res = await fetch(path, options);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `Request failed (${res.status})`);
  return data;
}

async function loadStatus() {
  state.status = await api("/api/status");
  const pill = $("mode-pill");
  if (state.status.demo) {
    pill.textContent = "Demo mode";
  } else if (!state.status.admin) {
    pill.textContent = "Needs administrator";
  } else {
    pill.textContent = "Administrator";
  }
  $("admin-banner").classList.toggle("hidden", state.status.admin || state.status.demo);
}

async function loadDrives() {
  if (state.refreshInFlight) return;
  state.refreshInFlight = true;
  try {
    await loadDrivesNow();
  } finally {
    state.refreshInFlight = false;
  }
}

async function loadDrivesNow() {
  const data = await api("/api/drives");
  state.drives = data.drives || [];
  if (state.selected) {
    state.selected = state.drives.find((d) => d.number === state.selected.number) || null;
  }
  if (state.autoSelect) {
    const safe = state.drives.filter((d) => d.safe);
    if (safe.length === 1) state.selected = safe[0];
    if (safe.length === 0) state.selected = null;
    if (safe.length > 1 && state.selected && !state.selected.safe) state.selected = null;
  }
  renderDrives();
  renderTarget();
  validateLabel();
}

function renderDrives() {
  const list = $("drive-list");
  list.innerHTML = "";
  $("drive-empty").classList.toggle("hidden", state.drives.length > 0);
  for (const drive of state.drives) {
    const btn = document.createElement("button");
    btn.type = "button";
    btn.className = "drive-card";
    if (state.selected && state.selected.number === drive.number) btn.classList.add("selected");
    if (!drive.safe) btn.classList.add("locked");
    const badges = [];
    badges.push(`<span class="badge">Disk ${drive.number}</span>`);
    badges.push(`<span class="badge">${drive.partitionStyle || "RAW"}</span>`);
    if (!(drive.partitions || []).length) badges.push(`<span class="badge warn">Uninitialized</span>`);
    if ((drive.partitions || []).length > 1) badges.push(`<span class="badge warn">${drive.partitions.length} partitions</span>`);
    if ((drive.partitions || []).some((p) => p.isEFI || p.isHidden || /iso/i.test(p.fileSystem || ""))) {
      badges.push(`<span class="badge warn">Bootable layout</span>`);
    }
    if (drive.safe) badges.push(`<span class="badge mint">USB</span>`);
    else badges.push(`<span class="badge danger">Blocked</span>`);
    btn.innerHTML = `
      <div class="drive-top">
        <div class="drive-name">${escapeHtml(drive.friendlyName || "USB drive")}</div>
        <div class="drive-size">${formatSize(drive.sizeBytes)}</div>
      </div>
      <div class="drive-meta">
        <span class="badge">${lettersOf(drive)}</span>
        <span class="badge">${escapeHtml(partitionSummary(drive))}</span>
      </div>
      <div class="badges">${badges.join("")}</div>
      ${drive.safe ? "" : `<div class="note">${escapeHtml(drive.unsafeReason || "This disk cannot be reset")}</div>`}
    `;
    btn.addEventListener("click", () => {
      if (!drive.safe || state.busy) return;
      state.selected = drive;
      renderDrives();
      renderTarget();
      validateLabel();
    });
    list.appendChild(btn);
  }
}

function renderTarget() {
  const chip = $("target-chip");
  if (!state.selected) {
    chip.textContent = "No drive selected";
    $("reset-btn").disabled = true;
    return;
  }
  chip.textContent = `${state.selected.friendlyName} · Disk ${state.selected.number}`;
  $("reset-btn").disabled = state.busy || !state.labelOk || !state.selected.safe || !(state.status.canReset);
  if (!state.busy) {
    const msg = $("progress-msg").textContent || "";
    if (!msg.startsWith("Drive restored") && !msg.startsWith("Reset failed")) {
      $("progress-msg").textContent = `Ready to reset ${state.selected.friendlyName}.`;
    }
  }
}

async function validateLabel() {
  const size = state.selected ? state.selected.sizeBytes : 0;
  const data = await api("/api/validate-label", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ fileSystem: state.fs, label: $("volume-label").value, sizeBytes: size }),
  });
  const label = data.label;
  state.labelOk = !!label.ok;
  $("label-hint").textContent = label.hint;
  $("label-count").textContent = `${($("volume-label").value || "").trim().length} / ${label.maxChars}`;
  $("volume-label").maxLength = label.maxChars;
  $("label-error").textContent = label.error || "";
  $("label-error").classList.toggle("hidden", !!label.ok);
  const fatNote = $("fat32-note");
  if (state.fs === "FAT32" && data.needsLargeFAT32) {
    fatNote.textContent = "This drive is larger than 32 GB. Windows tools often refuse FAT32 at this size. USB Resetter will format it with its built-in FAT32 writer if Windows declines.";
    fatNote.classList.remove("hidden");
  } else if (state.fs === "FAT32") {
    fatNote.textContent = "FAT32 works best for older devices. Labels are stored in uppercase.";
    fatNote.classList.remove("hidden");
  } else {
    fatNote.classList.add("hidden");
  }
  renderTarget();
}

function renderSteps(progress) {
  const steps = progress.steps || [];
  $("steps").innerHTML = steps
    .map((name, i) => {
      let cls = "";
      if (progress.done && progress.success) cls = "done";
      else if (i < progress.stepIndex) cls = "done";
      else if (i === progress.stepIndex && (progress.running || progress.done)) cls = "current";
      return `<li class="${cls}">${escapeHtml(name)}</li>`;
    })
    .join("");
  const pct = progress.done && progress.success ? 100 : Math.round(((progress.stepIndex || 0) / Math.max(steps.length, 1)) * 100);
  $("progress-bar").style.width = `${progress.running || progress.done ? pct : 0}%`;
  $("progress-msg").textContent = progress.message || "Waiting for a drive.";
  $("tech-log").textContent = (progress.log || []).join("\n");
}

function showResult(progress) {
  const box = $("result");
  if (!progress.done) {
    box.classList.add("hidden");
    return;
  }
  box.classList.remove("hidden", "ok", "bad");
  if (progress.success) {
    box.classList.add("ok");
    box.innerHTML = `<strong>Factory reset complete.</strong><div>The drive is now a single ${escapeHtml(state.fs)} volume${progress.driveLetter ? ` on ${progress.driveLetter}:` : ""}.</div>
      <button type="button" class="primary" id="open-explorer">Open in File Explorer</button>`;
    $("open-explorer").onclick = async () => {
      try {
        const opened = await api("/api/open-explorer", {
          method: "POST",
          headers: { "Content-Type": "application/json" },
          body: JSON.stringify({ letter: progress.driveLetter }),
        });
        if (opened.demo) {
          $("progress-msg").textContent = `Demo mode: File Explorer would open ${opened.path || opened.opened + ":\\"}`;
        } else {
          $("progress-msg").textContent = `Opened ${opened.path || opened.opened + ":\\"} in File Explorer.`;
        }
      } catch (err) {
        $("progress-msg").textContent = err.message || "Could not open File Explorer.";
      }
    };
  } else {
    box.classList.add("bad");
    box.innerHTML = `<strong>Reset failed.</strong><div>${escapeHtml(progress.error || "Unknown error")}</div>`;
  }
}

async function pollProgress() {
  const progress = await api("/api/progress");
  renderSteps(progress);
  if (progress.running) {
    state.busy = true;
    renderTarget();
    return;
  }
  if (progress.done) {
    state.busy = false;
    showResult(progress);
    renderTarget();
    await loadDrives();
    clearInterval(state.poll);
    state.poll = null;
  }
}

function openModal() {
  if (!state.selected) return;
  $("confirm-name").textContent = state.selected.friendlyName;
  $("confirm-size").textContent = formatSize(state.selected.sizeBytes);
  $("confirm-disk").textContent = `Disk ${state.selected.number}`;
  $("confirm-format").textContent = `${state.fs} · ${state.quick ? "Quick" : "Full"} · ${$("volume-label").value || "USB Drive"}`;
  $("modal").classList.remove("hidden");
}

function closeModal() {
  $("modal").classList.add("hidden");
}

async function startReset() {
  closeModal();
  $("result").classList.add("hidden");
  state.busy = true;
  renderTarget();
  await api("/api/reset", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      diskNumber: state.selected.number,
      confirmName: state.selected.friendlyName,
      confirmSizeBytes: state.selected.sizeBytes,
      fileSystem: state.fs,
      label: $("volume-label").value,
      quick: state.quick,
    }),
  });
  if (state.poll) clearInterval(state.poll);
  state.poll = setInterval(pollProgress, 200);
  pollProgress();
}

function escapeHtml(value) {
  return String(value)
    .replaceAll("&", "&amp;")
    .replaceAll("<", "&lt;")
    .replaceAll(">", "&gt;")
    .replaceAll('"', "&quot;");
}

function bind() {
  $("refresh-btn").onclick = () => loadDrives();
  $("auto-select").onchange = (e) => {
    state.autoSelect = e.target.checked;
    loadDrives();
  };
  $("fs-seg").querySelectorAll("button").forEach((btn) => {
    btn.onclick = () => {
      state.fs = btn.dataset.fs;
      $("fs-seg").querySelectorAll("button").forEach((b) => b.classList.toggle("active", b === btn));
      validateLabel();
    };
  });
  $("quick-btn").onclick = () => {
    state.quick = true;
    $("quick-btn").classList.add("active");
    $("full-btn").classList.remove("active");
    $("full-note").classList.add("hidden");
  };
  $("full-btn").onclick = () => {
    state.quick = false;
    $("full-btn").classList.add("active");
    $("quick-btn").classList.remove("active");
    $("full-note").classList.remove("hidden");
  };
  $("volume-label").oninput = () => validateLabel();
  $("reset-btn").onclick = openModal;
  $("cancel-btn").onclick = closeModal;
  $("confirm-btn").onclick = startReset;
  $("log-toggle").onclick = () => $("tech-log").classList.toggle("hidden");
  $("elevate-btn").onclick = async () => {
    await api("/api/elevate", { method: "POST" });
  };
  $("modal").addEventListener("click", (e) => {
    if (e.target.id === "modal") closeModal();
  });
  document.addEventListener("keydown", (e) => {
    if (e.key === "Escape") closeModal();
  });
}

async function boot() {
  bind();
  renderSteps({ steps: ["Safety check", "Wipe partition table", "Initialize partition style", "Create full-size partition", "Format volume", "Assign drive letter", "Verify factory reset"], stepIndex: 0, log: [] });
  await loadStatus();
  await loadDrives();
  setInterval(() => {
    if (!state.busy) loadDrives().catch(() => {});
  }, 5000);
}

boot().catch((err) => {
  $("progress-msg").textContent = err.message;
});
