import React, { type ComponentType } from 'react';
interface Props {
    children: React.ReactNode;
}
declare const Context: React.Context<any>;
export declare function useManagedConfig<T>(): T;
export declare const Provider: ({ children }: Props) => React.JSX.Element;
export declare function withManagedConfig<T, P extends React.JSX.IntrinsicAttributes = {}>(Component: ComponentType<P & {
    managedConfig: T;
}>): ComponentType<P>;
export default Context;
//# sourceMappingURL=context.d.ts.map