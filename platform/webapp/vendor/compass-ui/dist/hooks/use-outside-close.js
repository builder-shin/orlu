import { useEffect as o } from "react";
function v(t, e, u, n) {
  o(() => {
    if (!e) return;
    function r(d) {
      var c, s;
      const i = d.target;
      (c = t.current) != null && c.contains(i) || (s = n == null ? void 0 : n.current) != null && s.contains(i) || u();
    }
    return document.addEventListener("mousedown", r), () => document.removeEventListener("mousedown", r);
  }, [t, n, e, u]);
}
export {
  v as useOutsideClose
};
//# sourceMappingURL=use-outside-close.js.map
