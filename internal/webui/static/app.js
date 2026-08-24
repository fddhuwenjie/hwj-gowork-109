/* 接触网检修封锁与送电开通控制台前端逻辑 */
(function () {
  "use strict";

  var API = "/api/v1";

  function toast(msg, isError) {
    var el = document.getElementById("toast");
    el.textContent = msg;
    el.className = "toast" + (isError ? " error" : "");
    setTimeout(function () { el.className = "toast hidden"; }, 4000);
  }

  function fmtMs(ms) {
    if (!ms) return "-";
    var d = new Date(ms);
    function p(n) { return n < 10 ? "0" + n : "" + n; }
    return d.getFullYear() + "-" + p(d.getMonth() + 1) + "-" + p(d.getDate()) +
      " " + p(d.getHours()) + ":" + p(d.getMinutes());
  }

  function apiGet(path) {
    return fetch(API + path).then(function (res) {
      return res.json().then(function (body) {
        if (!res.ok) throw new Error(body.error ? body.error.message : "请求失败");
        return body;
      });
    });
  }

  function apiPost(path, payload) {
    return fetch(API + path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(payload || {})
    }).then(function (res) {
      return res.json().then(function (body) {
        if (!res.ok) throw new Error(body.error ? body.error.message : "请求失败");
        return body;
      });
    });
  }

  /* 标签页切换 */
  var tabs = document.querySelectorAll(".tab");
  tabs.forEach(function (tab) {
    tab.addEventListener("click", function () {
      tabs.forEach(function (t) { t.classList.remove("active"); });
      tab.classList.add("active");
      document.querySelectorAll(".panel").forEach(function (p) { p.classList.remove("active"); });
      document.getElementById("tab-" + tab.dataset.tab).classList.add("active");
    });
  });

  /* 健康检查 */
  function refreshHealth() {
    fetch("/healthz").then(function (res) {
      var el = document.getElementById("health");
      if (res.ok) {
        el.textContent = "运行正常";
        el.className = "badge badge-ok";
      } else {
        el.textContent = "异常";
        el.className = "badge badge-fail";
      }
    }).catch(function () {
      var el = document.getElementById("health");
      el.textContent = "无法连接";
      el.className = "badge badge-fail";
    });
  }

  /* 天窗编排 */
  var winCursor = "";
  var winCursorStack = [];

  function loadWindows(cursor) {
    var status = document.getElementById("win-status").value;
    var path = "/windows?limit=10" + (cursor ? "&cursor=" + cursor : "") +
      (status ? "&status=" + status : "");
    apiGet(path).then(function (data) {
      var tbody = document.getElementById("win-tbody");
      tbody.innerHTML = "";
      data.items.forEach(function (w) {
        var tr = document.createElement("tr");
        var adjacent = "-";
        try {
          var arr = JSON.parse(w.adjacent_lines_json || "[]");
          adjacent = arr.length ? arr.join(",") : "-";
        } catch (e) { /* 忽略解析失败 */ }
        tr.innerHTML =
          "<td>" + w.id + "</td><td>" + w.plan_id + "</td><td>" + w.zone_id + "</td>" +
          "<td>" + fmtMs(w.start_at) + "</td><td>" + fmtMs(w.end_at) + "</td>" +
          '<td class="status-' + w.status + '">' + w.status + "</td>" +
          "<td>" + adjacent + "</td><td>" + w.version + "</td>";
        var ops = document.createElement("td");
        if (w.status === "applied") {
          var grantBtn = document.createElement("button");
          grantBtn.textContent = "批准";
          grantBtn.className = "ghost";
          grantBtn.addEventListener("click", function () {
            var note = w.adjacent_lines_json !== "[]" ?
              window.prompt("存在受影响邻线，请输入校核结论", "邻线已确认") : "";
            if (note === null) return;
            apiPost("/windows/" + w.id + "/grant", {
              actor: "页面调度员", version: w.version,
              impact_confirmed: true, impact_note: note
            }).then(function () {
              toast("窗口已批准");
              loadWindows(winCursor);
            }).catch(function (err) { toast(err.message, true); });
          });
          ops.appendChild(grantBtn);
        }
        tr.appendChild(ops);
        tbody.appendChild(tr);
      });
      document.getElementById("win-next").disabled = !data.has_more;
      document.getElementById("win-prev").disabled = winCursorStack.length === 0;
      if (data.next_cursor) {
        document.getElementById("win-next").dataset.cursor = data.next_cursor;
      }
    }).catch(function (err) { toast(err.message, true); });
  }

  document.getElementById("win-refresh").addEventListener("click", function () {
    winCursor = ""; winCursorStack = [];
    loadWindows("");
  });
  document.getElementById("win-status").addEventListener("change", function () {
    winCursor = ""; winCursorStack = [];
    loadWindows("");
  });
  document.getElementById("win-next").addEventListener("click", function () {
    var next = this.dataset.cursor;
    if (!next) return;
    winCursorStack.push(winCursor);
    winCursor = next;
    loadWindows(next);
  });
  document.getElementById("win-prev").addEventListener("click", function () {
    var prev = winCursorStack.pop() || "";
    winCursor = prev;
    loadWindows(prev);
  });

  document.getElementById("win-apply-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var fd = new FormData(ev.target);
    apiPost("/windows", {
      plan_id: Number(fd.get("plan_id")),
      zone_id: Number(fd.get("zone_id")),
      start_at: Number(fd.get("start_at")),
      end_at: Number(fd.get("end_at"))
    }).then(function (w) {
      toast("窗口申请成功，ID=" + w.id);
      ev.target.reset();
      loadWindows("");
    }).catch(function (err) { toast(err.message, true); });
  });

  /* 封锁状态 */
  function loadBlockades() {
    apiGet("/blockades?limit=20").then(function (data) {
      var tbody = document.getElementById("blk-tbody");
      tbody.innerHTML = "";
      data.items.forEach(function (b) {
        var tr = document.createElement("tr");
        tr.innerHTML =
          "<td>" + b.id + "</td><td>" + b.window_id + "</td><td>" + b.zone_id + "</td>" +
          "<td>" + b.command_no + "</td><td>" + b.section_ids_json + "</td>" +
          '<td class="status-' + b.status + '">' + b.status + "</td>" +
          "<td>" + (b.timeout_flag ? "是" : "否") + "</td>" +
          "<td>" + fmtMs(b.lift_deadline_at) + "</td>";
        tbody.appendChild(tr);
      });
    }).catch(function (err) { toast(err.message, true); });
    apiGet("/groundings?limit=20").then(function (data) {
      var tbody = document.getElementById("gnd-tbody");
      tbody.innerHTML = "";
      data.items.forEach(function (g) {
        var tr = document.createElement("tr");
        tr.innerHTML =
          "<td>" + g.id + "</td><td>" + g.blockade_id + "</td>" +
          "<td>" + g.verifier + "</td><td>" + fmtMs(g.valid_until) + "</td>" +
          '<td class="status-' + g.status + '">' + g.status + "</td>" +
          "<td>" + g.section_ids_json + "</td>";
        tbody.appendChild(tr);
      });
    }).catch(function (err) { toast(err.message, true); });
  }

  document.getElementById("blk-refresh").addEventListener("click", loadBlockades);

  /* 缺陷复测 */
  function loadDefects() {
    var status = document.getElementById("def-status").value;
    apiGet("/defects?limit=20" + (status ? "&status=" + status : "")).then(function (data) {
      var tbody = document.getElementById("def-tbody");
      tbody.innerHTML = "";
      data.items.forEach(function (d) {
        var tr = document.createElement("tr");
        tr.innerHTML =
          "<td>" + d.id + "</td><td>" + d.window_id + "</td><td>" + (d.device_id || "-") + "</td>" +
          "<td>" + d.title + "</td><td>" + d.level + "</td>" +
          '<td class="status-' + d.status + '">' + d.status + "</td>" +
          "<td>" + d.escalations + "</td>";
        var ops = document.createElement("td");
        var btn = document.createElement("button");
        btn.textContent = "查看复测";
        btn.className = "ghost";
        btn.addEventListener("click", function () { loadRetests(d.id); });
        ops.appendChild(btn);
        tr.appendChild(ops);
        tbody.appendChild(tr);
      });
    }).catch(function (err) { toast(err.message, true); });
  }

  function loadRetests(defectID) {
    apiGet("/retests?limit=20&defect_id=" + defectID).then(function (data) {
      var tbody = document.getElementById("ret-tbody");
      tbody.innerHTML = "";
      data.items.forEach(function (t) {
        var tr = document.createElement("tr");
        tr.innerHTML =
          "<td>" + t.id + "</td><td>" + t.defect_id + "</td><td>" + t.result + "</td>" +
          "<td>" + (t.conclusion || "-") + "</td><td>" + t.tested_by + "</td>" +
          "<td>" + (t.accepted ? "已验收" : "未验收") + "</td>" +
          "<td>" + (t.late ? "迟到" : "-") + "</td>";
        tbody.appendChild(tr);
      });
    }).catch(function (err) { toast(err.message, true); });
  }

  document.getElementById("def-refresh").addEventListener("click", loadDefects);
  document.getElementById("def-status").addEventListener("change", loadDefects);

  /* 送电风险查询 */
  function renderList(id, items, render, emptyText) {
    var ul = document.getElementById(id);
    ul.innerHTML = "";
    if (!items || items.length === 0) {
      var li = document.createElement("li");
      li.textContent = emptyText || "暂无数据";
      ul.appendChild(li);
      return;
    }
    items.forEach(function (item) {
      var li = document.createElement("li");
      li.textContent = render(item);
      ul.appendChild(li);
    });
  }

  function loadRisk() {
    apiGet("/queries/unopened-sections?within_minutes=120").then(function (data) {
      renderList("risk-unopened", data.items, function (x) {
        return "窗口 " + x.window_id + "（分区 " + x.zone_id + "）区段 " +
          JSON.stringify(x.section_ids) + "，" + fmtMs(x.end_at) + " 前未开通";
      }, "无临期未开通区间");
    }).catch(function (err) { toast(err.message, true); });

    apiGet("/queries/zone-conflicts").then(function (data) {
      renderList("risk-conflicts", data.items, function (x) { return x.message; }, "无分区冲突");
    }).catch(function (err) { toast(err.message, true); });

    apiGet("/queries/defect-trends?days=30").then(function (data) {
      renderList("risk-trends", data.items, function (x) {
        return "设备 " + (x.device_id || "未关联") + " / 等级 " + x.level + "：" + x.count + " 次";
      }, "无重复缺陷");
    }).catch(function (err) { toast(err.message, true); });

    apiGet("/queries/grounding-expiring?within_minutes=60").then(function (data) {
      renderList("risk-grounding", data.items, function (g) {
        return "接地 " + g.id + "（封锁 " + g.blockade_id + "）将于 " + fmtMs(g.valid_until) + " 失效";
      }, "无临期接地措施");
    }).catch(function (err) { toast(err.message, true); });
  }

  document.getElementById("risk-refresh").addEventListener("click", loadRisk);

  document.getElementById("gap-form").addEventListener("submit", function (ev) {
    ev.preventDefault();
    var fd = new FormData(ev.target);
    apiGet("/queries/permit-gaps?window_id=" + Number(fd.get("window_id"))).then(function (data) {
      renderList("risk-gaps", data.gaps, function (g) { return "[" + g.code + "] " + g.message; },
        data.ready ? "前置条件齐备，可以开通" : "无缺口");
    }).catch(function (err) { toast(err.message, true); });
  });

  /* 初始化 */
  refreshHealth();
  loadWindows("");
  loadBlockades();
  loadDefects();
  loadRisk();
  setInterval(refreshHealth, 30000);
})();
