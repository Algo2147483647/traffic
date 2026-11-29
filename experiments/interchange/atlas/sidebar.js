"use strict";

(() => {
  const layout = document.querySelector("main");
  const sidebar = document.getElementById("sidebar");
  const splitter = document.getElementById("splitter");
  const toggle = document.getElementById("toggle-sidebar");
  let lastWidth = sidebar.getBoundingClientRect().width;
  let pointer = null;
  let grabOffset = 0;

  const limit = () =>
    Math.max(0, layout.clientWidth - splitter.offsetWidth - 1);
  function updateControls() {
    const open = !layout.hasAttribute("data-collapsed");
    toggle.textContent = open ? "‹" : "›";
    toggle.title = open ? "Collapse sidebar" : "Expand sidebar";
    toggle.setAttribute("aria-label", toggle.title);
    toggle.setAttribute("aria-expanded", String(open));
    splitter.setAttribute("aria-valuemax", String(limit()));
    splitter.setAttribute(
      "aria-valuenow",
      String(Math.round(sidebar.getBoundingClientRect().width)),
    );
  }
  function setWidth(value) {
    const width = Math.max(0, Math.min(value, limit()));
    layout.toggleAttribute("data-collapsed", width === 0);
    if (width > 0) {
      lastWidth = width;
      layout.style.setProperty("--sidebar-width", width + "px");
    }
    updateControls();
  }
  toggle.onclick = () => {
    if (layout.hasAttribute("data-collapsed")) setWidth(lastWidth);
    else {
      lastWidth = sidebar.getBoundingClientRect().width;
      setWidth(0);
    }
  };
  splitter.onpointerdown = (event) => {
    if (event.button !== 0 || pointer !== null) return;
    pointer = event.pointerId;
    grabOffset = event.clientX - splitter.getBoundingClientRect().left;
    splitter.setPointerCapture(pointer);
    event.preventDefault();
  };
  splitter.onpointermove = (event) => {
    if (event.pointerId === pointer)
      setWidth(
        event.clientX - layout.getBoundingClientRect().left - grabOffset,
      );
  };
  splitter.onpointerup =
    splitter.onpointercancel =
    splitter.onlostpointercapture =
      () => {
        pointer = null;
      };
  splitter.onkeydown = (event) => {
    const width = sidebar.getBoundingClientRect().width;
    const step = event.shiftKey ? 50 : 10;
    const widths = {
      ArrowLeft: width - step,
      ArrowRight: width + step,
      Home: 0,
      End: limit(),
    };
    if (!Object.hasOwn(widths, event.key)) return;
    event.preventDefault();
    setWidth(widths[event.key]);
  };
  new ResizeObserver(updateControls).observe(layout);
  updateControls();
})();
