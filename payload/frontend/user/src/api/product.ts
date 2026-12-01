import { api } from './client'
import type { PublicCategory } from '../utils/category'

export const productAPI = {
    list: (params?: any) => api.get('/public/products', { params }),
    detail: (slug: string) => api.get(`/public/products/${slug}`),
}

export const postAPI = {
    list: (params?: any) => api.get('/public/posts', { params }),
    detail: (slug: string) => api.get(`/public/posts/${slug}`),
}

export const bannerAPI = {
    list: (params?: any) => api.get('/public/banners', { params }),
}

export const categoryAPI = {
    list: (params?: any) => api.get('/public/categories', { params }),
    listWithProductCounts: async () => {
        const { data } = await api.get('/public/categories', { params: { include_product_counts: 1 } })
        return data.data as {
            categories: PublicCategory[]
            product_counts?: Partial<Record<number, number>>
        }
    },
}

export const memberLevelAPI = {
    list: () => api.get('/public/member-levels'),
}
