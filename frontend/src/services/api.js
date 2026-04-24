const API_BASE = '/api'

class ApiService {
  async request(endpoint, options = {}) {
    const response = await fetch(`${API_BASE}${endpoint}`, {
      ...options,
      credentials: 'include',
      headers: {
        'Content-Type': 'application/json',
        ...options.headers
      }
    })

    if (!response.ok) {
      const error = await response.json()
      throw new Error(error.error || 'Request failed')
    }

    return response.json()
  }

  // Auth
  register(email, password) {
    return this.request('/register', {
      method: 'POST',
      body: JSON.stringify({ email, password })
    })
  }

  login(email, password) {
    return this.request('/login', {
      method: 'POST',
      body: JSON.stringify({ email, password })
    })
  }

  logout() {
    return this.request('/logout', { method: 'POST' })
  }

  getMe() {
    return this.request('/me')
  }

  // Materials
  search(query) {
    return this.request(`/search?q=${encodeURIComponent(query)}`)
  }

  getTopMaterials() {
    return this.request('/materials/top')
  }

  getMaterial(id) {
    return this.request(`/materials/${id}`)
  }

  uploadMaterial(data) {
    return this.request('/upload', {
      method: 'POST',
      body: JSON.stringify(data)
    })
  }

  vote(materialId, value) {
    return this.request('/vote', {
      method: 'POST',
      body: JSON.stringify({ material_id: materialId, value })
    })
  }
}

export default new ApiService()