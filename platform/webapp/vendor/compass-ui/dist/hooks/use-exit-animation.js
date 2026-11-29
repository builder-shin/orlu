import { useState as s, useEffect as o } from "react";
function c(e, i) {
  const [t, n] = s(e), [u, r] = s(!1);
  return o(() => {
    if (e) {
      n(!0), r(!1);
      return;
    }
    if (!t) return;
    r(!0);
    const f = window.setTimeout(() => {
      n(!1), r(!1);
    }, i);
    return () => window.clearTimeout(f);
  }, [e, t, i]), { rendered: t, exiting: u };
}
export {
  c as useExitAnimation
};
//# sourceMappingURL=use-exit-animation.js.map
