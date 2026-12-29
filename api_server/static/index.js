// @ts-check
"use strict";

// Heading anchor links
document
  .querySelectorAll("h1[id], h2[id], h3[id], h4[id], h5[id], h6[id]")
  .forEach((h) => {
    const a = document.createElement("a");
    a.className = "autolink";
    a.href = "#" + h.id;
    a.textContent = "#";
    h.appendChild(a);
  });

// Light/dark theme toggle
(function () {
  const element = document.getElementById("add-share-button");
  if (!element) return;

  const isGerman = document.documentElement.lang === "de";
  const media = window.matchMedia("(prefers-color-scheme: dark)");

  const currentTheme = () => {
    const stored = document.documentElement.dataset.theme;
    if (stored === "light" || stored === "dark") return stored;
    return media.matches ? "dark" : "light";
  };

  const a = document.createElement("a");
  a.setAttribute("href", "#");
  const icon = document.createElement("span");
  icon.setAttribute("aria-hidden", "true");
  a.append(icon);

  const updateLabel = () => {
    const dark = currentTheme() === "dark";
    const label = isGerman
      ? dark
        ? "Heller Modus"
        : "Dunkler Modus"
      : dark
        ? "Light Mode"
        : "Dark Mode";
    icon.textContent = dark ? "☀️" : "🌙";
    a.setAttribute("aria-label", label);
    a.setAttribute("title", label);
  };

  a.addEventListener("click", (evt) => {
    evt.preventDefault();
    const next = currentTheme() === "dark" ? "light" : "dark";
    document.documentElement.dataset.theme = next;
    try {
      localStorage.setItem("theme", next);
    } catch (e) {}
    updateLabel();
  });

  updateLabel();
  media.addEventListener("change", updateLabel);

  element.append(document.createTextNode(" "));
  element.append(a);
})();

// Web Share button
(function () {
  if (typeof navigator.share !== "function") {
    console.warn("navigator.share is not a function");
    return;
  }

  const element = document.getElementById("add-share-button");
  if (!element) {
    console.warn("no share to add");
    return;
  }

  const a = document.createElement("a");
  const shareLabel =
    document.documentElement.lang !== "de" ? "Share" : "Teilen";
  a.setAttribute("href", "#");
  a.setAttribute("aria-label", shareLabel);
  a.setAttribute("title", shareLabel);
  const shareIcon = document.createElement("span");
  shareIcon.setAttribute("aria-hidden", "true");
  shareIcon.textContent = "🔗";
  a.append(shareIcon);

  element.append(document.createTextNode(" "));
  element.append(a);

  a.addEventListener("click", (evt) => {
    evt.preventDefault();

    const description = document.querySelector("meta[name=description]");
    const metaDescription =
      description && description.hasAttribute("content")
        ? (description.getAttribute("content") ?? undefined)
        : undefined;

    navigator.share({
      text: metaDescription,
      title: document.title,
      url: location.href,
    });
  });
})();

// Menu item sorting controls
(function () {
  const autoSortList = document.querySelector("ul#autosort-list");
  const autoSortUI = document.querySelector("#autosort-ui");
  if (!autoSortUI || !autoSortList) return;

  const increasingText = autoSortUI.getAttribute("data-increasing-text") ?? "";
  const decreasingText = autoSortUI.getAttribute("data-decreasing-text") ?? "";

  /** @type {Map<string, Set<string>>} */
  const criteriaCategories = new Map();

  const items = Array.from(autoSortList.querySelectorAll("li a"))
    .map((a) => {
      const li = a.parentElement;
      if (!li || li.tagName !== "LI") return null;

      const href = a.getAttribute("href");
      if (!href || !href.startsWith("#")) return null;

      const section = document.getElementById(href.substring(1));
      if (!section || section.tagName !== "ARTICLE") return null;

      const values = Array.from(section.querySelectorAll("tr"))
        .map(function (tr) {
          const details = tr.closest("details");
          const summary = details?.querySelector("summary");
          if (!summary) return null;
          const category = summary.textContent.trim();

          const th = tr.querySelector("th");
          const td = tr.querySelector("td");
          if (!th || !td) return null;

          const value = td.querySelector("math mn");
          if (!value) return null;
          const sort = parseFloat(value.textContent.replaceAll(",", "."));

          const attr = th.textContent.trim();

          let set = criteriaCategories.get(category);
          if (!set) {
            set = new Set();
            criteriaCategories.set(category, set);
          }
          set.add(attr);

          return /** @type {const} */ ([
            attr,
            {
              sort: sort,
              value: td.querySelector("math"),
            },
          ]);
        })
        .filter((e) => e !== null);

      return { li: li, values: new Map(values) };
    })
    .filter((e) => e !== null);

  /**
   * @param {string | null} criterion
   * @param {boolean} increasing
   */
  const doSort = (criterion, increasing) => {
    const sortedItems = items.slice(0).map((item, index) => {
      const value =
        criterion === null
          ? { sort: index, value: null }
          : (item.values.get(criterion) ?? { sort: 0, value: null });
      return {
        li: item.li,
        sort: value.sort,
        value: value.value,
      };
    });

    sortedItems.forEach((li) => autoSortList.removeChild(li.li));

    if (increasing) {
      sortedItems.sort((a, b) => a.sort - b.sort);
    } else {
      sortedItems.sort((a, b) => b.sort - a.sort);
    }

    sortedItems.forEach((elem) => {
      elem.li.classList.add("sorted-list-item");

      const span = elem.li.querySelector("span.sort-value");
      if (span && span.parentNode) {
        span.parentNode.removeChild(span);
      }

      if (elem.value) {
        const value = document.createElement("span");
        elem.li.appendChild(value);
        value.setAttribute("class", "sort-value");
        value.appendChild(document.createTextNode(" "));
        value.appendChild(elem.value.cloneNode(true));
      }

      autoSortList.appendChild(elem.li);
    });

    Array.from(autoSortUI.querySelectorAll("a")).forEach((a) => {
      const aCriterion = a.getAttribute("data-sort-criterion") ?? "";

      a.innerHTML = "";
      a.appendChild(document.createTextNode(aCriterion));

      if (aCriterion !== criterion) {
        a.classList.remove("active");
        a.removeAttribute("aria-current");
        a.setAttribute("data-sort-stage", "0");
        return;
      }

      a.classList.add("active");
      a.setAttribute("aria-current", "true");
      a.appendChild(document.createTextNode(" "));

      const info = document.createElement("span");
      if (increasing) {
        info.appendChild(document.createTextNode("+"));
        info.setAttribute("aria-description", increasingText);
      } else {
        info.appendChild(document.createTextNode("-"));
        info.setAttribute("aria-description", decreasingText);
      }

      a.appendChild(info);
    });
  };

  autoSortUI.innerHTML = "";

  criteriaCategories.forEach((criteria, category) => {
    const group = document.createElement("div");
    group.className = "sort-group";
    autoSortUI.appendChild(group);

    const label = document.createElement("span");
    label.className = "sort-group-label";
    label.textContent = category.replace(/\s*\([^)]*\)\s*$/, "");
    group.appendChild(label);

    const options = document.createElement("div");
    options.className = "sort-group-options";
    group.appendChild(options);

    criteria.forEach((criterion) => {
      const a = document.createElement("a");
      a.setAttribute("href", "#");
      a.setAttribute("data-sort-criterion", criterion);
      a.setAttribute("data-sort-stage", "0");

      a.appendChild(document.createTextNode(criterion));
      a.addEventListener("click", (evt) => {
        evt.preventDefault();

        const stage = a.getAttribute("data-sort-stage");
        if (stage === "0") {
          a.setAttribute("data-sort-stage", "1");
          doSort(criterion, true);
        } else if (stage === "1") {
          a.setAttribute("data-sort-stage", "2");
          doSort(criterion, false);
        } else {
          a.setAttribute("data-sort-stage", "0");
          doSort(null, true);
        }
      });

      options.appendChild(a);
    });
  });

  doSort(null, true);
})();

// Interactive tooltips for stats charts
(function () {
  /** @type {NodeListOf<SVGSVGElement>} */ (
    document.querySelectorAll("svg.stats-svg")
  ).forEach((svg) => {
    const circles = Array.from(svg.querySelectorAll("circle[data-idx]"));
    if (circles.length === 0) return;

    // Remove native SVG tooltips so they don't overlap the custom one; aria-label keeps the accessible name.
    svg.querySelectorAll("title").forEach((t) => t.remove());

    /**
     * @typedef {{
     *   circle: Element,
     *   series: string,
     *   value: string,
     *   color: string,
     * }} LinePoint
     */
    /** @type {Map<string, { x: number, label: string, points: LinePoint[] }>} */
    const byIdx = new Map();
    circles.forEach((c) => {
      const idx = c.getAttribute("data-idx") ?? "";
      let col = byIdx.get(idx);
      if (!col) {
        col = {
          x: parseFloat(c.getAttribute("cx") ?? "0"),
          label: c.getAttribute("data-label") ?? "",
          points: [],
        };
        byIdx.set(idx, col);
      }
      col.points.push({
        circle: c,
        series: c.getAttribute("data-series") ?? "",
        value: c.getAttribute("data-value") ?? "",
        color: c.getAttribute("data-color") ?? "",
      });
    });

    const columns = Array.from(byIdx.values()).sort((a, b) => a.x - b.x);
    const crosshair = svg.querySelector(".stats-crosshair");
    const vb = svg.viewBox.baseVal;
    const container = svg.parentElement;
    if (!container) return;

    const tooltip = document.createElement("div");
    tooltip.className = "stats-tooltip";
    tooltip.hidden = true;
    container.appendChild(tooltip);

    /** @type {Element[]} */
    let activeCircles = [];
    const clear = () => {
      if (crosshair) crosshair.setAttribute("visibility", "hidden");
      tooltip.hidden = true;
      activeCircles.forEach((c) => c.setAttribute("r", "3"));
      activeCircles = [];
    };

    /** @param {PointerEvent} evt */
    const show = (evt) => {
      const rect = svg.getBoundingClientRect();
      const svgX = ((evt.clientX - rect.left) / rect.width) * vb.width;

      let best = columns[0];
      let bestDist = Math.abs(svgX - best.x);
      for (let i = 1; i < columns.length; i++) {
        const d = Math.abs(svgX - columns[i].x);
        if (d < bestDist) {
          best = columns[i];
          bestDist = d;
        }
      }

      activeCircles.forEach((c) => c.setAttribute("r", "3"));
      activeCircles = best.points.map((p) => {
        p.circle.setAttribute("r", "5.5");
        return p.circle;
      });

      if (crosshair) {
        crosshair.setAttribute("x1", String(best.x));
        crosshair.setAttribute("x2", String(best.x));
        crosshair.setAttribute("visibility", "visible");
      }

      tooltip.innerHTML = "";
      const heading = document.createElement("div");
      heading.className = "stats-tooltip-title";
      heading.textContent = best.label;
      tooltip.appendChild(heading);

      best.points.forEach((p) => {
        const row = document.createElement("div");
        row.className = "stats-tooltip-row";

        const dot = document.createElement("span");
        dot.className = "stats-tooltip-dot";
        dot.style.backgroundColor = p.color;

        const name = document.createElement("span");
        name.textContent = p.series;

        const val = document.createElement("strong");
        val.textContent = p.value;

        row.append(dot, name, val);
        tooltip.appendChild(row);
      });

      tooltip.hidden = false;
      const cRect = container.getBoundingClientRect();
      const pxX = (best.x / vb.width) * rect.width + (rect.left - cRect.left);
      const tipW = tooltip.offsetWidth;
      const flipLeft = pxX + 14 + tipW > cRect.width;
      tooltip.style.left = (flipLeft ? pxX - tipW - 14 : pxX + 14) + "px";
      tooltip.style.top = rect.top - cRect.top + 32 + "px";
    };

    svg.addEventListener("pointermove", show);
    svg.addEventListener("pointerdown", show);
    svg.addEventListener("pointerleave", clear);
  });

  /** @type {NodeListOf<SVGSVGElement>} */ (
    document.querySelectorAll("svg.stats-stacked-svg")
  ).forEach((svg) => {
    const rects = Array.from(svg.querySelectorAll("rect[data-idx]"));
    if (rects.length === 0) return;

    svg.querySelectorAll("title").forEach((t) => t.remove());

    /**
     * @typedef {{
     *   series: string,
     *   value: string,
     *   color: string,
     * }} StackPoint
     */
    /** @type {Map<string, { x: number, label: string, points: StackPoint[] }>} */
    const byIdx = new Map();
    rects.forEach((r) => {
      const idx = r.getAttribute("data-idx") ?? "";
      let col = byIdx.get(idx);
      if (!col) {
        col = {
          x: parseFloat(r.getAttribute("data-cx") ?? "0"),
          label: r.getAttribute("data-label") ?? "",
          points: [],
        };
        byIdx.set(idx, col);
      }
      col.points.push({
        series: r.getAttribute("data-series") ?? "",
        value: r.getAttribute("data-value") ?? "",
        color: r.getAttribute("data-color") ?? "",
      });
    });

    // Reverse to match the visual top-to-bottom stack order.
    const columns = Array.from(byIdx.values()).sort((a, b) => a.x - b.x);
    columns.forEach((col) => col.points.reverse());

    const vb = svg.viewBox.baseVal;
    const container = svg.parentElement;
    if (!container) return;
    container.style.position = "relative";

    const tooltip = document.createElement("div");
    tooltip.className = "stats-tooltip";
    tooltip.hidden = true;
    container.appendChild(tooltip);

    const clear = () => {
      tooltip.hidden = true;
    };

    /** @param {PointerEvent} evt */
    const show = (evt) => {
      const rect = svg.getBoundingClientRect();
      const svgX = ((evt.clientX - rect.left) / rect.width) * vb.width;

      let best = columns[0];
      let bestDist = Math.abs(svgX - best.x);
      for (let i = 1; i < columns.length; i++) {
        const d = Math.abs(svgX - columns[i].x);
        if (d < bestDist) {
          best = columns[i];
          bestDist = d;
        }
      }

      tooltip.innerHTML = "";
      const heading = document.createElement("div");
      heading.className = "stats-tooltip-title";
      heading.textContent = best.label;
      tooltip.appendChild(heading);

      best.points.forEach((p) => {
        const row = document.createElement("div");
        row.className = "stats-tooltip-row";

        const dot = document.createElement("span");
        dot.className = "stats-tooltip-dot";
        dot.style.backgroundColor = p.color;

        const name = document.createElement("span");
        name.textContent = p.series;

        const val = document.createElement("strong");
        val.textContent = p.value;

        row.append(dot, name, val);
        tooltip.appendChild(row);
      });

      tooltip.hidden = false;
      const cRect = container.getBoundingClientRect();
      const pxX = (best.x / vb.width) * rect.width + (rect.left - cRect.left);
      const tipW = tooltip.offsetWidth;
      const flipLeft = pxX + 14 + tipW > cRect.width;
      tooltip.style.left = (flipLeft ? pxX - tipW - 14 : pxX + 14) + "px";
      tooltip.style.top = rect.top - cRect.top + 16 + "px";
    };

    svg.addEventListener("pointermove", show);
    svg.addEventListener("pointerdown", show);
    svg.addEventListener("pointerleave", clear);
  });
})();
