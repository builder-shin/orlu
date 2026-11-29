import { useState as n } from "react";
function i(e, r, t) {
  const l = e !== void 0, [s, c] = n(r ?? !1);
  return [l ? e : s, (o) => {
    l || c(o.target.checked), t == null || t(o);
  }];
}
export {
  i as useControllable
};
//# sourceMappingURL=use-controllable.js.map
