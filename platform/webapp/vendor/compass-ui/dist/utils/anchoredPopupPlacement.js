const f = 4, g = 48, h = 120, O = 1e3;
function A(t, n, e) {
  var H, d;
  const i = e.gap ?? 4, o = e.viewportMargin ?? 48, l = e.minHeight ?? 120, p = Math.max(e.preferredHeight, 0), s = ((H = e.bounds) == null ? void 0 : H.top) ?? 0, c = ((d = e.bounds) == null ? void 0 : d.bottom) ?? n, r = Math.max(
    0,
    c - t.bottom - i - o
  ), P = Math.max(
    0,
    t.top - s - i - o
  ), a = r < p && P > r ? "above" : "below", b = a === "below" ? r : P, _ = e.maxHeightCap != null ? Math.min(e.maxHeightCap, b) : b;
  return {
    placement: a,
    maxHeight: Math.max(l, _)
  };
}
function m(t) {
  const n = t.getBoundingClientRect(), e = n.top + t.clientTop, i = e + t.clientHeight;
  return {
    bounds: { top: e, bottom: i },
    anchorInContainer: (o) => ({
      left: o.left - n.left - t.clientLeft + t.scrollLeft,
      top: o.top - n.top - t.clientTop + t.scrollTop,
      bottom: o.bottom - n.top - t.clientTop + t.scrollTop,
      width: o.width
    }),
    clientHeight: t.clientHeight,
    scrollTop: t.scrollTop
  };
}
function w(t, n, e) {
  const i = e.gap ?? 4, o = e.width ?? t.width, l = e.zIndex ?? 1e3, p = e.containerFrame;
  if (p) {
    const c = p.anchorInContainer(t);
    if (n === "below")
      return {
        position: "absolute",
        top: c.bottom + i,
        left: c.left,
        width: o,
        zIndex: l
      };
    const r = c.top - p.scrollTop;
    return {
      position: "absolute",
      bottom: p.clientHeight - r + i,
      left: c.left,
      width: o,
      zIndex: l
    };
  }
  const s = e.viewportHeight ?? window.innerHeight;
  return n === "below" ? {
    position: "fixed",
    top: t.bottom + i,
    left: t.left,
    width: o,
    zIndex: l
  } : {
    position: "fixed",
    bottom: s - t.top + i,
    left: t.left,
    width: o,
    zIndex: l
  };
}
export {
  f as ANCHORED_POPUP_GAP,
  h as ANCHORED_POPUP_MIN_HEIGHT,
  g as ANCHORED_POPUP_VIEWPORT_MARGIN,
  O as ANCHORED_POPUP_Z_INDEX,
  w as computeAnchoredPopupFixedStyle,
  A as computeAnchoredPopupPlacement,
  m as getAnchoredPopupContainerFrame
};
//# sourceMappingURL=anchoredPopupPlacement.js.map
