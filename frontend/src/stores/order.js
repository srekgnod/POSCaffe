import { defineStore } from 'pinia'
import api from '@/api/axios'

export const useOrderStore = defineStore('order', {
  state: () => ({
    cart: [],
    orderType: 'dine_in',
    selectedTable: null,
    selectedCustomer: null,
    discountType: '',
    discountValue: 0,
    notes: '',
    activeOrders: [],
    loading: false,
  }),

  getters: {
    cartTotal: (state) => {
      return state.cart.reduce((sum, item) => sum + item.price * item.quantity, 0)
    },
    cartCount: (state) => {
      return state.cart.reduce((sum, item) => sum + item.quantity, 0)
    },
    discountAmount: (state) => {
      const subtotal = state.cart.reduce((sum, item) => sum + item.price * item.quantity, 0)
      if (state.discountType === 'percent') return subtotal * state.discountValue / 100
      if (state.discountType === 'fixed') return state.discountValue
      return 0
    },
    taxAmount() {
      return (this.cartTotal - this.discountAmount) * 0.10
    },
    serviceAmount() {
      return (this.cartTotal - this.discountAmount) * 0.05
    },
    grandTotal() {
      return this.cartTotal - this.discountAmount + this.taxAmount + this.serviceAmount
    },
  },

  actions: {
    addToCart(menu) {
      const existing = this.cart.find(
        (item) => item.menu_id === menu.id && item.variants === (menu.selectedVariants || '')
      )
      if (existing) {
        existing.quantity++
      } else {
        this.cart.push({
          menu_id: menu.id,
          name: menu.name,
          price: menu.price + (menu.variantPriceAdd || 0),
          quantity: 1,
          variants: menu.selectedVariants || '',
          notes: '',
          image: menu.image,
        })
      }
    },

    removeFromCart(index) {
      this.cart.splice(index, 1)
    },

    updateQuantity(index, qty) {
      if (qty <= 0) {
        this.cart.splice(index, 1)
      } else {
        this.cart[index].quantity = qty
      }
    },

    clearCart() {
      this.cart = []
      this.selectedTable = null
      this.selectedCustomer = null
      this.discountType = ''
      this.discountValue = 0
      this.notes = ''
    },

    async submitOrder() {
      this.loading = true
      try {
        const payload = {
          table_id: this.selectedTable?.id || '',
          customer_id: this.selectedCustomer?.id || '',
          order_type: this.orderType,
          items: this.cart.map((item) => ({
            menu_id: item.menu_id,
            quantity: item.quantity,
            variants: item.variants,
            notes: item.notes,
          })),
          notes: this.notes,
          discount_type: this.discountType,
          discount_value: this.discountValue,
        }
        const { data } = await api.post('/orders', payload)
        this.clearCart()
        return data
      } catch (error) {
        throw error.response?.data?.message || 'Failed to create order'
      } finally {
        this.loading = false
      }
    },

    async fetchActiveOrders() {
      try {
        const { data } = await api.get('/orders/active')
        this.activeOrders = data.data || []
      } catch (error) {
        console.error('Failed to fetch active orders:', error)
      }
    },
  },
})
