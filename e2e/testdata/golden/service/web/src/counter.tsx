import { customElement, noShadowDOM } from "solid-element";
import { createSignal } from "solid-js";

customElement("x-counter", { start: 0 }, (props: { start: number }, { element }) => {
  noShadowDOM();
  element.replaceChildren();
  const [count, setCount] = createSignal(Number(props.start));
  return (
    <button
      type="button"
      class="rounded bg-accent px-4 py-2 text-paper"
      onClick={() => setCount((n) => n + 1)}
    >
      Count: {count()}
    </button>
  );
});
