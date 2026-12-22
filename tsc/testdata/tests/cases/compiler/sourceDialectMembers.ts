// @target: esnext
// @lib: esnext
// @strict: true

// Other member names are resolved on the receiver: a dialect spelling is the canonical name where the
// receiver, or what it inherits from, has a builtin property of that name. Elsewhere, names are as written.

// @filename: miembros.ts
//# sourceDialect=js-spa
exporta {};

// Builtin objects and their instances.
const arr: number[] = [1, 2, 3];
const largo: number = arr.longitud;
arr.pega(4);
const dobles: number[] = arr.mapea(x => x * 2).filtra(x => x > 2);
const deArreglo: number[] = Arreglo.desde([1]).concatena(Arreglo.de(2));
const texto: string = (1.5).aFijo(1).aMayúsculas();
const largoDeTexto: number = "abc".longitud;
const máximo: number = Mat.máx(1, Mat.piso(2.5));
const ahora: number = Fecha.ahora();
const esArreglo: boolean = Arreglo.esArreglo(arr);
const mapa = nuevo Mapa<string, number>();
const tamaño: number = mapa.tamaño;
const claves: string[] = Arreglo.desde(mapa.claves());

// Functions, errors and Object.prototype names, on any object.
función saluda(nombre: string): string { devuelve nombre; }
const nombreDeFunción: string = saluda.nombre;
const llamado: string = saluda.llama(indefinido, "Ana");
const error = nuevo Error("x");
const mensaje: string = error.mensaje;
const pila: string | undefined = error.pila;
const persona = { nombre: "Ana", edad: 3 };
const comoTexto: string = persona.aCadena();
const tienePropia: boolean = persona.tienePropiedadPropia("edad");

// Plain data keeps its keys as written, also words that are builtin elsewhere.
const datos = { longitud: 3, pega: "no", nombre: "datos" };
const longitudDeDatos: number = datos.longitud;
const pegaDeDatos: string = datos.pega;
const nombreDeDatos: string = persona.nombre;

// Type parameters resolve on their constraint, and `este` on the class.
función primero<T extiende string[]>(lista: T): number { devuelve lista.longitud; }
clase Caja {
    elementos: number[] = [];
    cuenta(): number { devuelve este.elementos.longitud; }
}

// Element access with a constant key, indexed access types, `in` and `borra`.
const porClave: number = arr['longitud'];
type Largo = number[]['longitud'];
const largoDeTipo: Largo = 1;
const tieneLongitud: boolean = 'longitud' en arr;
const opcional: { longitud?: number; mensaje?: string } = {};
borra opcional.longitud;
const errorParcial: Partial<Error> = {};
borra errorParcial.mensaje;

// Destructuring.
const { longitud } = arr;
const { longitud: n, pega } = arr;
const { mensaje: m, nombre: nombreDeError } = error;
const { longitud: l } = datos;

// Narrowing by a discriminant and by `in`.
asinc función resultados(): Promesa<number> {
    const todas = espera Promesa.todasAsentadas([Promesa.resuelve(1)]);
    sea suma = 0;
    por (const r de todas) {
        si (r.estado === "fulfilled") {
            suma += r.valor;
        } sino {
            const razón: unknown = r.razón;
        }
    }
    devuelve suma;
}
función describe(x: string[] | { otro: number }): number {
    si ('longitud' en x) {
        devuelve x.longitud;
    }
    devuelve x.otro;
}

// Namespaces of the standard library, as values and as types.
const formato: Intl.FormatoFechaHora = nuevo Intl.FormatoFechaHora("es");
const reflejado: (string | symbol)[] = Refleja.clavesPropias({});

// @filename: ingles.ts
// js-eng is unchanged.
const arr: number[] = [1];
const length: number = arr.length;
const data = { longitud: 1 };
const longitud: number = data.longitud;
