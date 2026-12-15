import { createElement } from "react";

export function Items({ items }: { items: string[] }) {
  return createElement("ul", null, items.map((item) => createElement("li", null, item)));
}
