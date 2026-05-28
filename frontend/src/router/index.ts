import { createRouter, createWebHistory } from "vue-router";

const router = createRouter({
  history: createWebHistory(),
  routes: [
    {
      path: "/",
      name: "map-home",
      component: () => import("@/pages/MapHomePage.vue")
    },
    {
      path: "/search",
      name: "search",
      component: () => import("@/pages/SearchPage.vue")
    },
    {
      path: "/places/:placeId",
      name: "place-detail",
      component: () => import("@/pages/PlaceDetailPage.vue"),
      props: true
    },
    {
      path: "/profile",
      name: "profile",
      component: () => import("@/pages/ProfilePage.vue")
    },
    {
      path: "/profile/arrivals",
      name: "profile-arrivals",
      component: () => import("@/pages/ProfileCollectionPage.vue"),
      props: {
        mode: "arrivals"
      }
    },
    {
      path: "/profile/lords",
      name: "profile-lords",
      component: () => import("@/pages/ProfileCollectionPage.vue"),
      props: {
        mode: "lords"
      }
    },
    {
      path: "/profile/saved-places",
      name: "profile-saved-places",
      component: () => import("@/pages/ProfileCollectionPage.vue"),
      props: {
        mode: "saved"
      }
    },
    {
      path: "/profile/settings",
      name: "profile-settings",
      component: () => import("@/pages/ProfileSettingsPage.vue")
    }
  ]
});

export default router;
