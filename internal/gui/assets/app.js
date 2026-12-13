let estatesCache = [];
let currentTruth = null;
let lastGradeReport = null;

async function api(path, opts = {}) {
  const res = await fetch(path, opts);
  const data = await res.json().catch(() => ({}));
  if (!res.ok) throw new Error(data.error || `HTTP ${res.status}`);
  return data;
}

function esc(s) {
  return String(s ?? "").replace(/[&<>"']/g, c => ({ "&":"&amp;","<":"&lt;",">":"&gt;",'"':"&quot;","'":"&#39;" }[c]));
}

function initTabs() {
  document.querySelectorAll(".tab").forEach(btn => {
    btn.addEventListener("click", () => {
      document.querySelectorAll(".tab").forEach(b => b.classList.remove("active"));
      document.querySelectorAll(".panel").forEach(p => p.classList.remove("active"));
      btn.classList.add("active");
      document.getElementById("tab-" + btn.dataset.tab).classList.add("active");
      if (btn.dataset.tab === "live") loadLiveStatus();
      if (btn.dataset.tab === "explorer") loadExplorer();
      if (btn.dataset.tab === "grade") loadGradePostures();
    });
  });
}

async function checkHealth() {
  const pill = document.getElementById("health-pill");
  try {
    const h = await api("/healthz");
    pill.textContent = `Healthy v${h.version || "1.0"} · ${h.estates_dir}`;
  } catch (e) {
    pill.textContent = "Health error";
    pill.style.background = "#ffebe9";
    pill.style.color = "#a40e26";
  }
}

async function refreshEstates(selectName) {
  const data = await api("/api/estates");
  estatesCache = data.estates || [];
  const selects = ["live-estate-select", "exp-estate-select", "grade-estate-select"];
  selects.forEach(id => {
    const sel = document.getElementById(id);
    const prev = selectName || sel.value;
    sel.innerHTML = "";
    if (estatesCache.length === 0) {
      sel.innerHTML = `<option value="">(no built estates yet)</option>`;
      return;
    }
    estatesCache.forEach(e => {
      const opt = document.createElement("option");
      opt.value = e.name;
      opt.textContent = `${e.name} (${e.industry}/${e.size} · ${e.summary.total_assets} assets)`;
      sel.appendChild(opt);
    });
    if (prev && estatesCache.some(e => e.name === prev)) sel.value = prev;
  });
}

// Tab 1: Build Estate
document.getElementById("build-form").addEventListener("submit", async ev => {
  ev.preventDefault();
  const btn = document.getElementById("b-submit");
  btn.disabled = true;
  btn.textContent = "Building...";
  try {
    const payload = {
      estate_name: document.getElementById("b-name").value.trim(),
      size: document.getElementById("b-size").value,
      industry: document.getElementById("b-industry").value,
      seed: document.getElementById("b-seed").value.trim(),
      hygiene: document.getElementById("b-hygiene").value,
      live_cap: parseInt(document.getElementById("b-livecap").value || "0", 10) || 0,
      epoch: document.getElementById("b-epoch").value.trim(),
      epochs: document.getElementById("b-epochs").value.trim(),
      base_port: parseInt(document.getElementById("b-baseport").value || "18000", 10) || 18000,
    };
    const res = await api("/api/build", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload),
    });
    document.getElementById("build-result").classList.remove("hidden");
    document.getElementById("build-muster-cmd").textContent = res.muster_cmd;
    let mdText = res.estate_md;
    if (res.siblings && res.siblings.length > 0) {
      mdText = `=== EPOCH SEQUENCE (${res.siblings.length} sibling estates) ===\n` +
        res.siblings.map(sb => `  - ${sb.id} | epoch=${sb.epoch} | base_port=${sb.base_port} | drift_events=${(sb.drift_events || []).length}`).join("\n") +
        "\n\n" + mdText;
    }
    document.getElementById("build-md").textContent = mdText;
    const s = res.summary;
    document.getElementById("build-kpis").innerHTML = `
      <div class="kpi"><div class="val">${s.total_assets}</div><div class="lbl">Total Assets</div></div>
      <div class="kpi"><div class="val">${s.by_tier.live || 0}</div><div class="lbl">Live Tier</div></div>
      <div class="kpi"><div class="val">${s.by_tier.fixture || 0}</div><div class="lbl">Fixture Tier</div></div>
      <div class="kpi"><div class="val">${s.by_tier.dormant || 0}</div><div class="lbl">Dormant Tier</div></div>
      <div class="kpi"><div class="val">${s.campaign_count || 0}</div><div class="lbl">Campaigns</div></div>
      <div class="kpi"><div class="val">${s.vulnerable_packages || 0}/${s.total_packages || 0}</div><div class="lbl">Vuln SBOM Pkgs</div></div>
      <div class="kpi"><div class="val">${s.declaration_errors || 0}</div><div class="lbl">CMDB Errors</div></div>
      <div class="kpi"><div class="val">${s.divergent_count || 0}</div><div class="lbl">Divergences</div></div>
    `;
    await refreshEstates(res.name);
  } catch (e) {
    alert("Build failed: " + e.message);
  } finally {
    btn.disabled = false;
    btn.textContent = "Build Estate";
  }
});

document.getElementById("copy-muster-btn").addEventListener("click", () => {
  const txt = document.getElementById("build-muster-cmd").textContent;
  navigator.clipboard?.writeText(txt);
});

// Tab 2: Live Tier Control
async function loadLiveStatus() {
  const name = document.getElementById("live-estate-select").value;
  if (!name) return;
  try {
    const st = await api(`/api/estates/${encodeURIComponent(name)}/status`);
    const ds = document.getElementById("live-discovery-status");
    const dd = document.getElementById("live-discovery-detail");
    if (st.discovery) {
      ds.className = "pill ok";
      ds.textContent = `REGISTERED (${st.discovery.window})`;
      dd.innerHTML = `Path: <code>${esc(st.discovery_path)}</code> &middot; UpAt: <code>${esc(st.discovery.up_at)}</code> &middot; Scope: <code>${esc(st.discovery.scope_path)}</code>`;
    } else {
      ds.className = "pill";
      ds.textContent = "NOT REGISTERED (down)";
      dd.textContent = st.discovery_path ? `Will be written to ${st.discovery_path} on up.` : "";
    }
    const sc = st.schedules || {};
    document.getElementById("live-schedule-kpis").innerHTML = `
      <div class="kpi"><div class="val">${(st.containers || []).length}</div><div class="lbl">Active Containers</div></div>
      <div class="kpi"><div class="val">${sc.always || 0}</div><div class="lbl">Profile: always</div></div>
      <div class="kpi"><div class="val">${sc["window-overnight"] || 0}</div><div class="lbl">Profile: overnight</div></div>
      <div class="kpi"><div class="val">${sc["window-dr"] || 0}</div><div class="lbl">Profile: dr</div></div>
    `;
    const cb = document.getElementById("live-containers-body");
    if (!st.containers || st.containers.length === 0) {
      cb.innerHTML = `<tr><td colspan="5">No live containers running.</td></tr>`;
    } else {
      cb.innerHTML = st.containers.map(c => `
        <tr>
          <td><code>${esc(c.name)}</code></td>
          <td>${esc(c.service)}</td>
          <td><span class="pill ${c.state === "running" ? "ok" : "warn"}">${esc(c.state)}</span></td>
          <td>${esc(c.status)}</td>
          <td><code>${esc(c.publishers)}</code></td>
        </tr>`).join("");
    }
    const pb = document.getElementById("live-ports-body");
    pb.innerHTML = (st.ports || []).map(p => `
      <tr>
        <td><code>${esc(p.id)}</code></td>
        <td><code>${esc(p.address)}</code></td>
        <td>${esc(p.protocol)}</td>
        <td>${esc(p.kind)}</td>
        <td>${esc(p.role)}</td>
        <td><span class="pill">${esc(p.schedule)}</span></td>
        <td><span class="pill ${p.expected_class === "hybrid" ? "ok" : "warn"}">${esc(p.expected_class)}</span></td>
        <td>${p.linked_to ? `<code>${esc(p.linked_to)}</code>` : ""}</td>
      </tr>`).join("");
  } catch (e) {
    showLiveMsg("Error loading status: " + e.message);
  }
}

function showLiveMsg(msg) {
  const el = document.getElementById("live-msg");
  el.textContent = msg;
  el.classList.remove("hidden");
}

document.getElementById("live-estate-select").addEventListener("change", loadLiveStatus);
document.getElementById("live-refresh-btn").addEventListener("click", loadLiveStatus);

document.getElementById("live-up-btn").addEventListener("click", async () => {
  const name = document.getElementById("live-estate-select").value;
  const win = document.getElementById("live-window-select").value;
  if (!name) return;
  showLiveMsg(`Starting live tier for ${name} (window=${win})...`);
  try {
    await api(`/api/estates/${encodeURIComponent(name)}/up`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ at: win }),
    });
    showLiveMsg(`Live tier started for ${name} (window=${win}).`);
    await loadLiveStatus();
  } catch (e) {
    showLiveMsg("Start failed: " + e.message);
  }
});

document.getElementById("live-down-btn").addEventListener("click", async () => {
  const name = document.getElementById("live-estate-select").value;
  if (!name) return;
  showLiveMsg(`Stopping and cleaning live tier for ${name}...`);
  try {
    await api(`/api/estates/${encodeURIComponent(name)}/down`, { method: "POST" });
    showLiveMsg(`Live tier torn down cleanly for ${name}.`);
    await loadLiveStatus();
  } catch (e) {
    showLiveMsg("Stop failed: " + e.message);
  }
});

document.getElementById("live-delete-btn").addEventListener("click", async () => {
  const name = document.getElementById("live-estate-select").value;
  if (!name) return;
  if (!confirm(`Tear down and permanently delete estate "${name}" from disk?`)) return;
  showLiveMsg(`Deleting estate ${name}...`);
  try {
    await api(`/api/estates/${encodeURIComponent(name)}/delete`, { method: "POST" });
    showLiveMsg(`Deleted estate ${name}.`);
    await refreshEstates();
    await loadLiveStatus();
  } catch (e) {
    showLiveMsg("Delete failed: " + e.message);
  }
});

// Tab 3: Estate Explorer
async function loadExplorer() {
  const name = document.getElementById("exp-estate-select").value;
  if (!name) return;
  currentTruth = await api(`/api/estates/${encodeURIComponent(name)}/truth`);
  document.getElementById("exp-ca-list").innerHTML = (currentTruth.cas || []).map(c =>
    `<li><strong>${esc(c.id)}</strong> — ${esc(c.common_name)} (${esc(c.key_type)}-${c.key_size}${c.is_root ? ", ROOT" : ", parent=" + esc(c.parent_id)}${c.is_acquired ? ", ACQUIRED" : ""})</li>`
  ).join("");
  const divs = (currentTruth.assets || []).filter(a => a.divergent && a.tier === "live");
  document.getElementById("exp-div-list").innerHTML = divs.length === 0 ? "<li>None</li>" :
    divs.map(d => `<li><code>${esc(d.target)}</code> &rarr; <code>${esc(d.linked_to)}</code> (configured: <strong>${esc(d.configured_class)}</strong> vs observed: <strong>${esc(d.observed_class)}</strong>)</li>`).join("");
  const camps = currentTruth.campaigns || [];
  document.getElementById("exp-camp-list").innerHTML = camps.length === 0 ? "<li>None</li>" :
    camps.map(c => `<li><strong>${esc(c.id)}</strong> (${esc(c.kind)}, ${c.affected_count} affected) — ${esc(c.title)}</li>`).join("");
  const sw = currentTruth.software || [];
  document.getElementById("exp-sw-list").innerHTML = sw.length === 0 ? "<li>None</li>" :
    sw.slice(0, 60).map(h => {
      const vulns = (h.packages || []).filter(p => p.vulnerable);
      return `<li><code>${esc(h.rel_path)}</code> (${esc(h.tier)}) — ${(h.packages || []).length} pkgs, <strong>${vulns.length} vulnerable</strong>${vulns.length ? " (" + vulns.map(v => esc(v.vuln_id)).join(", ") + ")" : ""}</li>`;
    }).join("");
  const decls = currentTruth.declaration_errors || [];
  document.getElementById("exp-decl-list").innerHTML = decls.length === 0 ? "<li>None</li>" :
    decls.slice(0, 60).map(e => `<li><span class="pill err">${esc(e.kind)}</span> <code>${esc(e.asset_id)}</code> — claimed <code>${esc(e.claimed)}</code> vs actual <code>${esc(e.actual)}</code></li>`).join("");
  renderExplorerTable();
}

function renderExplorerTable() {
  if (!currentTruth) return;
  const tier = document.getElementById("exp-tier-filter").value;
  const cls = document.getElementById("exp-class-filter").value;
  const divOnly = document.getElementById("exp-div-only").checked;
  const q = document.getElementById("exp-search").value.trim().toLowerCase();

  const filtered = (currentTruth.assets || []).filter(a => {
    if (tier && a.tier !== tier) return false;
    if (cls && a.expected_class !== cls) return false;
    if (divOnly && !a.divergent) return false;
    if (q) {
      const hay = `${a.id} ${a.scope_id} ${a.target} ${a.role} ${a.unit} ${(a.faults || []).join(" ")}`.toLowerCase();
      if (!hay.includes(q)) return false;
    }
    return true;
  });
  document.getElementById("exp-count").textContent = filtered.length;
  document.getElementById("exp-assets-body").innerHTML = filtered.slice(0, 500).map(a => `
    <tr>
      <td><code>${esc(a.id)}</code></td>
      <td><span class="pill">${esc(a.tier)}</span></td>
      <td><code>${esc(a.scope_id)}</code></td>
      <td><code>${esc(a.target)}</code></td>
      <td>${esc(a.category)}</td>
      <td>${esc(a.role)} / ${esc(a.unit)}</td>
      <td><span class="pill ${a.expected_class === "hybrid" ? "ok" : a.expected_class === "unknown" ? "err" : "warn"}">${esc(a.expected_class)}</span></td>
      <td>${a.campaign_id ? `<code>${esc(a.campaign_id)}</code>` : ""}</td>
      <td>${esc(a.not_after || "")}</td>
      <td>${(a.faults || []).map(f => `<span class="pill err">${esc(f)}</span>`).join(" ")}</td>
    </tr>`).join("");
}

["exp-estate-select"].forEach(id => document.getElementById(id).addEventListener("change", loadExplorer));
["exp-tier-filter", "exp-class-filter", "exp-div-only", "exp-search"].forEach(id =>
  document.getElementById(id).addEventListener("input", renderExplorerTable)
);

// Tab 4: Grade Record
async function loadGradePostures() {
  const name = document.getElementById("grade-estate-select").value;
  const sel = document.getElementById("grade-saved-select");
  sel.innerHTML = "";
  if (!name) {
    sel.innerHTML = `<option value="">(no estate selected)</option>`;
    return;
  }
  try {
    const res = await api(`/api/estates/${encodeURIComponent(name)}/postures`);
    const files = res.files || [];
    if (files.length === 0) {
      sel.innerHTML = `<option value="">(no *.dsse.json in estate folder yet — upload or paste below)</option>`;
    } else {
      files.forEach(f => {
        const opt = document.createElement("option");
        opt.value = f;
        opt.textContent = f;
        sel.appendChild(opt);
      });
    }
  } catch {
    sel.innerHTML = `<option value="">(could not list posture files)</option>`;
  }
}

document.getElementById("grade-estate-select").addEventListener("change", loadGradePostures);

document.getElementById("grade-file").addEventListener("change", async ev => {
  const f = ev.target.files[0];
  if (!f) return;
  document.getElementById("grade-textarea").value = await f.text();
});

document.getElementById("grade-run-btn").addEventListener("click", async () => {
  const name = document.getElementById("grade-estate-select").value;
  const win = document.getElementById("grade-window-select").value;
  const savedFile = document.getElementById("grade-saved-select").value;
  const rec = document.getElementById("grade-textarea").value.trim();
  if (!name) {
    alert("Select an estate first.");
    return;
  }
  if (!rec && !savedFile) {
    alert("No saved posture.dsse.json found in the estate folder. Run muster scan first, upload a file, or paste DSSE JSON.");
    return;
  }
  try {
    const rep = await api(`/api/estates/${encodeURIComponent(name)}/grade`, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ record: rec, record_file: savedFile, at: win }),
    });
    lastGradeReport = rep;
    document.getElementById("grade-result").classList.remove("hidden");
    document.getElementById("grade-export-btn").classList.remove("hidden");
    document.getElementById("grade-verdict").innerHTML = rep.passed
      ? `<span class="pill ok">PASS</span> All ${rep.total_expected} expected findings verified`
      : `<span class="pill err">FAIL</span> ${rep.missed} missed, ${rep.misclassified} misclassified`;
    document.getElementById("grade-meta").textContent = `Record ${rep.record_id} · ScanTime ${rep.scan_timestamp} · Window ${rep.window}`;
    document.getElementById("grade-kpis").innerHTML = `
      <div class="kpi"><div class="val">${rep.total_expected}</div><div class="lbl">Expected</div></div>
      <div class="kpi"><div class="val">${rep.found}</div><div class="lbl">Found</div></div>
      <div class="kpi"><div class="val">${rep.missed}</div><div class="lbl">Missed</div></div>
      <div class="kpi"><div class="val">${rep.misclassified}</div><div class="lbl">Misclassified</div></div>
    `;
    document.getElementById("grade-tier-body").innerHTML = ["live","fixture","dormant"].map(t => {
      const c = rep.by_tier[t] || { total:0, found:0, missed:0, misclassified:0 };
      return `<tr><td>${t}</td><td>${c.total}</td><td>${c.found}</td><td>${c.missed}</td><td>${c.misclassified}</td></tr>`;
    }).join("");
    document.getElementById("grade-class-body").innerHTML = ["hybrid","classical-only","unknown","pqc"].map(k => {
      const c = rep.by_class[k] || { total:0, found:0, missed:0, misclassified:0 };
      return `<tr><td>${k}</td><td>${c.total}</td><td>${c.found}</td><td>${c.missed}</td><td>${c.misclassified}</td></tr>`;
    }).join("");
    const campEntries = Object.entries(rep.by_campaign || {});
    document.getElementById("grade-campaign-body").innerHTML = campEntries.length === 0
      ? `<tr><td colspan="5">No campaign-tagged assets in truth.</td></tr>`
      : campEntries.map(([id, c]) => `<tr><td><code>${esc(id)}</code></td><td>${c.total}</td><td>${c.found}</td><td>${c.missed}</td><td>${c.misclassified}</td></tr>`).join("");
    document.getElementById("grade-items-body").innerHTML = (rep.items || []).slice(0, 500).map(it => `
      <tr>
        <td><span class="pill ${it.status === "found" ? "ok" : "err"}">${esc(it.status)}</span></td>
        <td>${esc(it.tier)}</td>
        <td><code>${esc(it.scope_id)}</code></td>
        <td><code>${esc(it.target)}</code></td>
        <td>${esc(it.category)}</td>
        <td>${esc(it.expected_class)} &rarr; ${esc(it.observed_class || "—")}</td>
        <td>${esc(it.expected_expiry || "—")}</td>
        <td>${esc((it.reasons || []).join("; "))}</td>
      </tr>`).join("");
  } catch (e) {
    alert("Grade failed: " + e.message);
  }
});

document.getElementById("grade-export-btn").addEventListener("click", () => {
  if (!lastGradeReport) return;
  const blob = new Blob([JSON.stringify(lastGradeReport, null, 2)], { type: "application/json" });
  const a = document.createElement("a");
  a.href = URL.createObjectURL(blob);
  a.download = `grade-${lastGradeReport.estate_name}-${lastGradeReport.window}.json`;
  a.click();
});

initTabs();
checkHealth();
refreshEstates();
