import { createRouter, createWebHistory } from 'vue-router';
import TicketList from '../views/TicketList.vue';
import TicketDetail from '../views/TicketDetail.vue';

const routes = [
  {
    path: '/',
    name: 'Home',
    component: TicketList
  },
  {
    path: '/ticket/:id',
    name: 'TicketDetail',
    component: TicketDetail,
    props: true
  }
];

const router = createRouter({
  history: createWebHistory(),
  routes
});

export default router;
