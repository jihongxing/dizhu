import { createRouter, createWebHistory } from "vue-router";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      name: "local-food-home",
      component: () => import("@/pages/LocalFoodHomePage.vue")
    },
    {
      path: "/search",
      name: "search",
      component: () => import("@/pages/LocalFoodSearchPage.vue")
    },
    {
      path: "/regions/:regionId",
      name: "local-food-region",
      component: () => import("@/pages/LocalFoodHomePage.vue")
    },
    {
      path: "/foods/:foodId",
      name: "food-detail",
      component: () => import("@/pages/FoodDetailPage.vue")
    },
    {
      path: "/shops/:shopId",
      name: "shop-detail",
      component: () => import("@/pages/ShopDetailPage.vue")
    },
    {
      path: "/discover",
      name: "discover",
      component: () => import("@/pages/EvidencePage.vue")
    },
    {
      path: "/evidence",
      redirect: "/discover"
    },
    {
      path: "/evidence/new",
      name: "evidence-new",
      component: () => import("@/pages/EvidenceNewPage.vue")
    },
    {
      path: "/profile",
      name: "profile",
      component: () => import("@/pages/ProfilePage.vue")
    },
    {
      path: "/profile/saved",
      name: "profile-saved",
      component: () => import("@/pages/ProfileSavedItemsPage.vue")
    },
    {
      path: "/profile/subscriptions",
      name: "profile-subscriptions",
      component: () => import("@/pages/ProfileSubscriptionsPage.vue")
    },
    {
      path: "/profile/settings",
      name: "profile-settings",
      component: () => import("@/pages/ProfileSettingsPage.vue")
    },
    {
      path: "/:pathMatch(.*)*",
      name: "not-found",
      component: () => import("@/pages/NotFoundPage.vue")
    }
  ]
});

export default router;
