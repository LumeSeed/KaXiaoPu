export function isSoldOutProduct(product: { is_sold_out?: boolean; stock_status?: string }): boolean {
  return product.is_sold_out === true || product.stock_status === 'out_of_stock'
}

export function soldOutLast<T>(items: readonly T[], isSoldOut: (item: T) => boolean): T[] {
  const available: T[] = []
  const soldOut: T[] = []
  for (const item of items) {
    const destination = isSoldOut(item) ? soldOut : available
    destination.push(item)
  }
  return available.concat(soldOut)
}

interface CategorizedProduct {
  id: number
  category_id?: number
  category?: { id: number } | null
  is_sold_out?: boolean
  stock_status?: string
}

// The card view has no category headers. Preserve the category of each card slot.
export function soldOutLastByCategory<T extends CategorizedProduct>(products: readonly T[]): T[] {
  const categories = new Map<number, { items: T[]; next: number }>()
  const categoryId = (product: T) => product.category_id || product.category?.id || 0

  for (const product of products) {
    const id = categoryId(product)
    let category = categories.get(id)
    if (!category) {
      category = { items: [], next: 0 }
      categories.set(id, category)
    }
    category.items.push(product)
  }
  for (const category of categories.values()) {
    category.items = soldOutLast(category.items, isSoldOutProduct)
  }
  return products.map(product => {
    const category = categories.get(categoryId(product))!
    return category.items[category.next++]!
  })
}
