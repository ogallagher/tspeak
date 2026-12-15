// @jsx: preserve
// @noEmit: true

// @filename: jsx.tsx
//# sourceDialect=ts-spa
declare namespace JSX {
    interfaz Element {}
    interfaz IntrinsicElements {
        [nombre: string]: any;
    }
}
const a = <div clase="x" función={1}>{cierto ? "sí" : "no"}</div>;
const b = <función />;
const c = <sea-elemento data-devuelve="1" />;
const d = <function />;
