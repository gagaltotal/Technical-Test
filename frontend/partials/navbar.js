function navbar(title) {
  return `
  <div class="flex justify-between items-center mb-6">
    <h1 class="text-2xl font-bold">${title}</h1>

    <div class="flex gap-2">
      <a href="dashboard.html" class="px-4 py-2 bg-gray-200 rounded">Dashboard</a>
      <a href="purchase.html" class="px-4 py-2 bg-green-600 text-white rounded">Purchase</a>

      ${
        getRole() === "admin"
          ? 
          `<a href="admin-items.html" class="px-4 py-2 bg-purple-600 text-white rounded">Admin Items</a>
           <a href="admin-supplier.html" class="px-4 py-2 bg-purple-600 text-white rounded">Admin Supplier</a>`
          : ``
      }

      <button onclick="logout()" class="px-4 py-2 bg-red-600 text-white rounded">
        Logout
      </button>
    </div>
  </div>
  `
}
