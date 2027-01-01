import type { Sprite } from "./grid";

/** Draws each look once, because an animation asks for the same few again and again. */
export function remember<Look extends object>(draw: (look: Look) => Sprite) {
  const drawn = new Map<string, Sprite>();
  return (look: Look): Sprite => {
    const key = JSON.stringify(look);
    const sprite = drawn.get(key) ?? draw(look);
    drawn.set(key, sprite);
    return sprite;
  };
}
