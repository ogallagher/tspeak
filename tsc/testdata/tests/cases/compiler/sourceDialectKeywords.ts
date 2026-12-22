// @strict: true
// @target: esnext
// @noEmit: true

// @filename: otro.ts
export const otro = 1;

// @filename: keywords.ts
//# sourceDialect=ts-spa
importa { otro } desde "./otro";

exporta interfaz Forma {
    readonly nombre: string;
    area(): number;
}

type Claves = keyof Forma;
declare const desconocido: unknown;

clase Base {
    protegido constructor(público nombre: string) {}
}

exporta clase Cuadrado extiende Base implementa Forma {
    privado estático cuenta = 0;
    constructor(privado lado: number) {
        super("cuadrado");
        Cuadrado.cuenta++;
    }
    ten doble(): number {
        devuelve este.lado * 2;
    }
    pon doble(valor: number) {
        este.lado = valor / 2;
    }
    area(): number {
        devuelve este.lado * este.lado;
    }
}

type Resultado = number | nulo;

exporta función calcula(formas: Forma[]): Resultado {
    sea total = otro;
    por (const forma de formas) {
        si (forma instanciade Cuadrado) {
            continúa;
        } sino {
            total += forma.area();
        }
    }
    por (const clave en { a: 1 }) {
        total += clave.longitud;
    }
    mientras (cierto) {
        rompe;
    }
    haz {
        total--;
    } mientras (falso);
    cambio (tipode total) {
        caso "number":
            rompe;
        defecto:
            lanza nuevo Error("no es un número");
    }
    prueba {
        total++;
    } atrapa (e) {
        depurador;
    } enfin {
        total++;
    }
    devuelve total === 0 ? nulo : total;
}

exporta asinc función* genera(): AsyncGenerator<number, vacío, unknown> {
    cede espera Promesa.resuelve(1);
}

const objeto: { clave?: number, función: number, devuelve: number } = { clave: 1, función: 2, devuelve: 3 };
borra objeto.clave;
const hayClave = "clave" en objeto;
const suma = objeto.función + objeto.devuelve;
const nada: vacío = vacío 0;
const afirmado = desconocido como string;
enum Color { Rojo }
var variable = Color.Rojo;
