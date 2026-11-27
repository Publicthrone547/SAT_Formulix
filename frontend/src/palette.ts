// Every topic has its own colour: a vivid fill for bands, filled bubbles and
// the desk, and a darker ink for outlines and text on paper (contrast with
// white of at least 4.7). The brand colour is Formulix's own green.
export type Colour = { fill: string; ink: string };

export const brand: Colour = { fill: "#18B26B", ink: "#11814D" };

export const topicColours: Record<string, Colour> = {
  area: { fill: "#FF5A36", ink: "#DE2800" },
  solids: { fill: "#FF7A00", ink: "#B85800" },
  scale: { fill: "#18B26B", ink: "#11814D" },
  angles: { fill: "#00B3C7", ink: "#007C8A" },
  similar: { fill: "#3D7BFF", ink: "#1E66FF" },
  right: { fill: "#8A5CFF", ink: "#7F4DFF" },
  trig: { fill: "#E040C0", ink: "#CC21AA" },
  circles: { fill: "#FF3D7F", ink: "#E5004E" },
  "circle-eq": { fill: "#7BC62D", ink: "#4F7F1D" },
};

export function colour(topic?: string | null): Colour {
  return (topic && topicColours[topic]) || brand;
}

/** CSS custom properties that paint a subtree in a topic's colour. */
export function paint(topic?: string | null): Record<string, string> {
  const c = colour(topic);
  return { "--fill": c.fill, "--ink": c.ink };
}
