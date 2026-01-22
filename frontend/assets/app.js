// ================== CONFIG ==================
const API = "http://localhost:3000"

// ================== TOKEN HELPERS ==================
function getToken() {
  return localStorage.getItem("token")
}

function parseJwt(token) {
  try {
    const base64Url = token.split('.')[1]
    const base64 = base64Url.replace(/-/g, '+').replace(/_/g, '/')
    const jsonPayload = decodeURIComponent(
      atob(base64)
        .split('')
        .map(c => '%' + ('00' + c.charCodeAt(0).toString(16)).slice(-2))
        .join('')
    )
    return JSON.parse(jsonPayload)
  } catch {
    return null
  }
}

function getRole() {
  const t = getToken()
  if (!t) return null
  const payload = parseJwt(t)
  return payload ? payload.role : null
}

// ================== ROUTE GUARD ==================
(function () {
  const path = location.pathname
  const t = getToken()

  if (t && path.includes("login")) {
    location.href = "dashboard.html"
    return
  }

  if (!t && !path.includes("login") && !path.includes("register")) {
    location.href = "login.html"
    return
  }

  if (path.includes("admin") && getRole() !== "admin") {
    location.href = "dashboard.html"
  }
})()

// ================== AJAX WRAPPER ==================
function api(method, url, data, cb) {
  const t = getToken()
  const isAuthRoute = url.includes("login") || url.includes("register")

  $.ajax({
    method,
    url: API + url,
    contentType: "application/json",
    data: data ? JSON.stringify(data) : null,
    headers: !isAuthRoute && t ? { Authorization: "Bearer " + t } : {},
    success: cb,
    error: x => {
      // token invalid / expired
      if (x.status === 401 && !isAuthRoute) {
        Swal.fire({
          title: "Session Expired",
          text: "Session anda habis. Login kembali?",
          icon: "warning",
          showCancelButton: true,
          confirmButtonText: "Ya, Login",
          cancelButtonText: "Tidak"
        }).then(res => {
          if (res.isConfirmed) {
            localStorage.removeItem("token")
            location.href = "login.html"
          }
          
        })
        return
      }

      Swal.fire(
        "Error",
        x.responseJSON?.message || "Server error",
        "error"
      )
    }
  })
}

// ================== LOGOUT ==================
function logout() {
  Swal.fire({
    title: "Logout?",
    text: "Yakin ingin logout?",
    icon: "question",
    showCancelButton: true,
    confirmButtonText: "Ya",
    cancelButtonText: "Tidak"
  }).then(res => {
    if (res.isConfirmed) {
      api("POST", "/logout", null, () => {
        localStorage.removeItem("token")
        location.href = "login.html"
      })
    }
  })
}