import { createApp } from "vue";
import { createPinia } from "pinia";
import App from "@/app/App.vue";
import router from "@/router";
import { i18n } from "@/i18n";
import { registerPwa } from "@/pwa/register";
import "@/styles/main.css";

const app = createApp(App);

app.use(createPinia());
app.use(router);
app.use(i18n);

registerPwa();

app.mount("#app");
