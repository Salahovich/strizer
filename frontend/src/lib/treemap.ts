export interface Rect {
  x: number
  y: number
  width: number
  height: number
}

/**
 * Lays rectangles next to each other so that each has the area of its size, and
 * is as close to a square as possible (Bruls, Huizing and van Wijk). The sizes
 * have to be sorted, the biggest first.
 */
export function squarify(sizes: number[], space: Rect): Rect[] {
  const total = sizes.reduce((sum, size) => sum + size, 0)
  const rects: Rect[] = []
  if (total <= 0 || space.width <= 0 || space.height <= 0) return sizes.map(() => ({ ...space, width: 0, height: 0 }))
  const scale = (space.width * space.height) / total
  let { x, y, width, height } = space
  let start = 0
  while (start < sizes.length) {
    const side = Math.min(width, height)
    let end = start
    let sum = 0
    let worst = Infinity
    while (end < sizes.length) {
      const next = sum + sizes[end]! * scale
      const ratio = Math.max(
        (side * side * sizes[start]! * scale) / (next * next),
        (next * next) / (side * side * Math.max(sizes[end]! * scale, 1e-9)),
      )
      if (ratio > worst) break
      worst = ratio
      sum = next
      end++
    }
    const thick = side > 0 ? sum / side : 0
    let along = 0
    for (let index = start; index < end; index++) {
      const long = thick > 0 ? (sizes[index]! * scale) / thick : 0
      rects.push(
        width >= height
          ? { x, y: y + along, width: thick, height: long }
          : { x: x + along, y, width: long, height: thick },
      )
      along += long
    }
    if (width >= height) [x, width] = [x + thick, width - thick]
    else [y, height] = [y + thick, height - thick]
    start = end
  }
  return rects
}
