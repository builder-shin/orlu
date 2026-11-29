function u(r, t) {
  if (typeof document > "u") return t;
  const o = getComputedStyle(document.documentElement).getPropertyValue(r).trim(), e = /^(\d*\.?\d+)(ms|s)$/.exec(o);
  if (!e) return t;
  const n = parseFloat(e[1]);
  return e[2] === "s" ? n * 1e3 : n;
}
export {
  u as readDurationMs
};
//# sourceMappingURL=duration.js.map
