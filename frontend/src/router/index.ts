import { createRouter, createWebHistory } from 'vue-router'
import { accessToken, ensureAccessToken } from '@/lib/token'
import { authApi } from '@/api/client'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  scrollBehavior(to, from, saved) {
    if (to.name === 'dashboard' && to.hash.startsWith('#invite-')) {
      const target = document.getElementById(to.hash.slice(1))
      return { el: target ?? '#inbox', top: 24 }
    }
    if (to.hash === '#inbox') return { el: '#inbox', top: 16 }
    if (saved) return saved
    if (to.path !== from.path) return { top: 0 }
  },
  routes: [
    {
      path: '/year/2026',
      name: 'recap',
      component: () => import('@/views/RecapView.vue'),
      meta: { auth: true },
    },
    ...(import.meta.env.DEV
      ? [
          { path: '/lab/dashboard', redirect: '/dashboard' },
          { path: '/lab', redirect: '/login' },
        ]
      : []),
    {
      path: '/login',
      name: 'login',
      component: () => import('@/views/LoginView.vue'),
      meta: { guest: true },
    },
    {
      path: '/register',
      redirect: '/login',
    },
    {
      path: '/',
      redirect: '/dashboard',
    },
    {
      path: '/dashboard',
      name: 'dashboard',
      component: () => import('@/views/DashboardView.vue'),
      meta: { auth: true },
    },
    {
      path: '/users',
      name: 'users',
      component: () => import('@/views/UsersView.vue'),
      meta: { auth: true },
    },
    {
      // Canonical, shareable URL. The literal "@" disambiguates from the
      // legacy UUID route below; the component reads `route.params.username`
      // and resolves it via the v2 profile endpoint.
      path: '/user/@:username',
      name: 'user-profile-by-username',
      component: () => import('@/views/UserProfileView.vue'),
      meta: { auth: true, back: true },
    },
    {
      // Legacy: profile by UUID. The component performs a router.replace to
      // the @username URL once the profile is loaded.
      path: '/user/:id',
      name: 'user-profile',
      component: () => import('@/views/UserProfileView.vue'),
      meta: { auth: true, back: true },
    },
    {
      path: '/leaderboard',
      name: 'leaderboard',
      component: () => import('@/views/LeaderboardView.vue'),
      meta: { auth: true },
    },
    {
      path: '/connections',
      name: 'connections',
      component: () => import('@/views/ConnectionsView.vue'),
      meta: { auth: true },
    },
    {
      path: '/intimacy-leaderboard',
      redirect: '/leaderboard',
    },
    {
      path: '/settings',
      name: 'settings',
      component: () => import('@/views/SettingsView.vue'),
      meta: { auth: true, back: true },
    },
    {
      path: '/profile',
      redirect: '/dashboard',
    },
    {
      path: '/feed',
      name: 'feed',
      component: () => import('@/views/FeedView.vue'),
      meta: { auth: true },
    },
    {
      path: '/admin',
      name: 'admin',
      component: () => import('@/views/AdminView.vue'),
      meta: { auth: true, admin: true, back: true },
    },
  ],
})

router.beforeEach(async (to, _from, next) => {
  let token = accessToken.value

  // Try a silent refresh for both auth- AND guest-only routes. Without this,
  // a logged-in user opening /login directly (no in-memory
  // access token but a valid refresh cookie) would still see the form
  // instead of being bounced to /dashboard.
  if (!token && (to.meta.auth || to.meta.guest)) {
    token = await ensureAccessToken()
  }

  if (to.meta.auth && !token) {
    next('/login')
  } else if (to.meta.guest && token) {
    next('/dashboard')
  } else if (to.meta.admin) {
    // Verify admin role against the server, not just localStorage.
    try {
      const res = await authApi.me()
      const user = res.data
      localStorage.setItem('user', JSON.stringify(user))
      if (user?.role !== 'admin') {
        next('/dashboard')
      } else {
        next()
      }
    } catch {
      next('/dashboard')
    }
  } else {
    next()
  }
})

export default router
