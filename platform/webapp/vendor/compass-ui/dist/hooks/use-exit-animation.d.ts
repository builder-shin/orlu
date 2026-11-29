/**
 * Keeps a panel mounted through its exit animation. While `open` is true the
 * panel renders normally. When `open` flips false, the panel keeps rendering
 * for `durationMs` with `exiting: true` so an exit animation can play before
 * the DOM node is removed.
 */
export declare function useExitAnimation(open: boolean, durationMs: number): {
    rendered: boolean;
    exiting: boolean;
};
//# sourceMappingURL=use-exit-animation.d.ts.map