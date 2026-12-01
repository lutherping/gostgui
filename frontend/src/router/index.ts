import { createRouter, createWebHashHistory } from 'vue-router'
import Dashboard from '../views/Dashboard.vue'
import QuickWizards from '../views/QuickWizards.vue'
import Services from '../views/Services.vue'
import Nodes from '../views/Nodes.vue'
import ProxyChains from '../views/ProxyChains.vue'
import Governance from '../views/Governance.vue'
import NetworkTest from '../views/NetworkTest.vue'
import Configurations from '../views/Configurations.vue'
import Logs from '../views/Logs.vue'
import Settings from '../views/Settings.vue'

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/', redirect: '/dashboard' },
    { path: '/dashboard', name: 'Dashboard', component: Dashboard },
    { path: '/wizards', name: 'QuickWizards', component: QuickWizards },
    { path: '/services', name: 'Services', component: Services },
    { path: '/nodes', name: 'Nodes', component: Nodes },
    { path: '/chains', name: 'ProxyChains', component: ProxyChains },
    { path: '/governance', name: 'Governance', component: Governance },
    { path: '/network-test', name: 'NetworkTest', component: NetworkTest },
    { path: '/configurations', name: 'Configurations', component: Configurations },
    { path: '/logs', name: 'Logs', component: Logs },
    { path: '/settings', name: 'Settings', component: Settings },
  ],
})

export default router
