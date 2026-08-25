// cam-svaj 前端：所有数字都来自后端 /api/svaj，页面不写死曲线。
(function () {
  "use strict";

  var el = function (id) { return document.getElementById(id); };

  var profile = el("profile");
  var lift = el("lift");
  var betaDeg = el("betaDeg");
  var omega = el("omega");
  var points = el("points");
  var resultBox = el("resultBox");
  var errorBox = el("errorBox");

  function showError(msg) {
    errorBox.hidden = false;
    errorBox.textContent = "后端错误: " + msg;
    resultBox.textContent = "";
  }

  function clearError() {
    errorBox.hidden = true;
    errorBox.textContent = "";
  }

  function readParams() {
    return {
      profile: profile.value,
      lift: parseFloat(lift.value),
      beta_deg: parseFloat(betaDeg.value),
      omega: parseFloat(omega.value),
      points: parseInt(points.value, 10)
    };
  }

  function postJSON(url, body) {
    return fetch(url, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body)
    }).then(function (resp) {
      return resp.json().then(function (data) {
        return { ok: resp.ok, status: resp.status, data: data };
      });
    });
  }

  function renderResult(resp) {
    var peaks = resp.peaks;
    var cont = resp.continuity;
    resultBox.textContent = "";
    var table = document.createElement("table");
    table.className = "peaks";
    table.innerHTML =
      "<tr><th>量</th><th>闭式峰值</th><th>网格实测峰值</th></tr>" +
      "<tr><td>v_max (mm/s)</td><td>" + peaks.v_max_closed.toFixed(4) + "</td>" +
      "<td>" + peaks.v_max_grid.toFixed(4) + "</td></tr>" +
      "<tr><td>a_max (mm/s²)</td><td>" + peaks.a_max_closed.toFixed(4) + "</td>" +
      "<td>" + peaks.a_max_grid.toFixed(4) + "</td></tr>" +
      "<tr><td>j_max (mm/s³)</td><td>" + peaks.j_max_closed.toFixed(4) + "</td>" +
      "<td>" + peaks.j_max_grid.toFixed(4) + "</td></tr>" +
      "<tr><td>v_max 所在 θ</td><td colspan=\"2\">" + peaks.v_max_at_theta_deg.toFixed(2) + "°</td></tr>";
    resultBox.appendChild(table);

    var note = document.createElement("p");
    note.className = "note";
    note.textContent =
      "端点检查: s(0)=" + cont.start_s.toFixed(4) + " (ok=" + cont.start_s_ok + "), " +
      "s(β)=" + cont.lift_end_s.toFixed(4) + " (ok=" + cont.lift_end_s_ok + "), " +
      "v(β)=" + cont.lift_end_v.toFixed(4) + " (ok=" + cont.lift_end_v_ok + "), " +
      "a(β)=" + cont.lift_end_a.toFixed(4) + " → " + cont.message;
    resultBox.appendChild(note);

    drawCurve(el("sSvg"), resp.curve, "s", "位移 s (mm)", resp.spec.lift);
    drawCurve(el("aSvg"), resp.curve, "a", "加速度 a (mm/s²)", null);
  }

  // drawCurve 用后端返回的点列画 SVG 折线。series 是 /api/svaj 的
  // curve 数组，key 是里面要画的字段（s 或 a）。全部来自后端。
  function drawCurve(svg, series, key, label, highlightY) {
    svg.innerHTML = "";
    var W = 680, H = 260, padL = 46, padR = 12, padT = 14, padB = 28;
    var xs = series.map(function (p) { return p.theta_deg; });
    var ys = series.map(function (p) { return p[key]; });
    var xMin = Math.min.apply(null, xs);
    var xMax = Math.max.apply(null, xs);
    var yMin = Math.min.apply(null, ys);
    var yMax = Math.max.apply(null, ys);
    if (xMax === xMin) xMax = xMin + 1;
    if (yMax === yMin) { yMax = yMin + 1; yMin = yMin - 1; }
    // 加速度曲线让 0 轴保持可见。
    if (yMin > 0) yMin = 0;
    if (yMax < 0) yMax = 0;
    var spanY = yMax - yMin;

    function px(x) { return padL + (x - xMin) / (xMax - xMin) * (W - padL - padR); }
    function py(y) { return padT + (yMax - y) / spanY * (H - padT - padB); }

    var defs = svg.appendChild(svgNode("defs"));
    var gx = svgNode("linearGradient");
    gx.setAttribute("id", "gx" + key);
    gx.setAttribute("x1", "0"); gx.setAttribute("x2", "1");
    for (var i = 0; i <= 5; i++) {
      var st = svgNode("stop");
      st.setAttribute("offset", (i / 5 * 100) + "%");
      st.setAttribute("stop-color", i % 2 ? "#f6f8fa" : "#ffffff");
      gx.appendChild(st);
    }
    defs.appendChild(gx);

    svg.appendChild(svgNode("rect"))
      .setAttribute("x", padL - 8);
    var grid = svg.appendChild(svgNode("g"));
    grid.setAttribute("stroke", "#e3e6ea");
    grid.setAttribute("stroke-width", "1");
    for (var xi = 0; xi <= 4; xi++) {
      var xv = xMin + (xMax - xMin) * xi / 4;
      var xl = grid.appendChild(svgNode("line"));
      xl.setAttribute("x1", px(xv)); xl.setAttribute("x2", px(xv));
      xl.setAttribute("y1", padT); xl.setAttribute("y2", H - padB);
    }
    for (var yi = 0; yi <= 4; yi++) {
      var yv = yMin + spanY * yi / 4;
      var yl = grid.appendChild(svgNode("line"));
      yl.setAttribute("y1", py(yv)); yl.setAttribute("y2", py(yv));
      yl.setAttribute("x1", padL - 8); yl.setAttribute("x2", W - padR);
      var txt = svg.appendChild(svgNode("text"));
      txt.setAttribute("x", padL - 10); txt.setAttribute("y", py(yv) + 4);
      txt.setAttribute("text-anchor", "end");
      txt.setAttribute("font-size", "11");
      txt.textContent = yv.toFixed(3);
    }
    for (var xj = 0; xj <= 4; xj++) {
      var xv2 = xMin + (xMax - xMin) * xj / 4;
      var txt2 = svg.appendChild(svgNode("text"));
      txt2.setAttribute("x", px(xv2)); txt2.setAttribute("y", H - 10);
      txt2.setAttribute("text-anchor", "middle");
      txt2.setAttribute("font-size", "11");
      txt2.textContent = xv2.toFixed(0) + "°";
    }

    var poly = svg.appendChild(svgNode("polyline"));
    poly.setAttribute("fill", "none");
    poly.setAttribute("stroke", key === "s" ? "#1a7f37" : "#b35900");
    poly.setAttribute("stroke-width", "2");
    poly.setAttribute("points", series.map(function (p) {
      return px(p.theta_deg) + "," + py(p[key]);
    }).join(" "));

    if (highlightY !== null) {
      var ref = svg.appendChild(svgNode("line"));
      ref.setAttribute("x1", px(xMin)); ref.setAttribute("x2", px(xMax));
      ref.setAttribute("y1", py(highlightY)); ref.setAttribute("y2", py(highlightY));
      ref.setAttribute("stroke", "#999");
      ref.setAttribute("stroke-dasharray", "4 3");
    }

    var title = svg.appendChild(svgNode("text"));
    title.setAttribute("x", padL); title.setAttribute("y", 14);
    title.setAttribute("font-size", "13");
    title.textContent = label;
  }

  function svgNode(name) {
    return document.createElementNS("http://www.w3.org/2000/svg", name);
  }

  function compute() {
    clearError();
    var body = readParams();
    postJSON("/api/svaj", body).then(function (res) {
      if (!res.ok) {
        showError(res.data.error || ("HTTP " + res.status));
        return;
      }
      renderResult(res.data);
    }).catch(function (err) {
      showError(String(err));
    });
  }

  function loadExample(name) {
    fetch("/examples/" + name + ".json").then(function (resp) {
      return resp.json();
    }).then(function (ex) {
      profile.value = ex.profile || "cycloid";
      lift.value = ex.lift;
      betaDeg.value = ex.beta_deg;
      omega.value = ex.omega;
      points.value = 73;
      compute();
    }).catch(function (err) {
      showError("加载算例失败: " + err);
    });
  }

  el("computeBtn").addEventListener("click", compute);
  el("loadExample").addEventListener("click", function () {
    loadExample(el("exampleSelect").value);
  });

  // 初次进入直接加载内置摆线算例并核算。
  loadExample("cycloid-30");
})();
