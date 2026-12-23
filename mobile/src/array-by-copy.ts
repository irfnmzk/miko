function toSorted<Item>(this: Item[], compare?: (left: Item, right: Item) => number): Item[] {
  const copy = [...this];
  copy.sort(compare);
  return copy;
}

function findLast<Item>(this: Item[], matches: (item: Item) => boolean): Item | undefined {
  for (let index = this.length - 1; index >= 0; index -= 1) {
    const item = this[index];
    if (item !== undefined && matches(item)) return item;
  }
  return undefined;
}

function addMissing(name: string, method: unknown): void {
  if (typeof Reflect.get(Array.prototype, name) === "function") return;
  Object.defineProperty(Array.prototype, name, {
    value: method,
    writable: true,
    configurable: true,
  });
}

export function addArrayByCopy(): void {
  addMissing("toSorted", toSorted);
  addMissing("findLast", findLast);
}
