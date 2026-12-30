import { createApp } from "vue";
import App from "./App.vue";
import { spriteMarkup } from "./assets/sprite";
import "./styles.css";

// One inline icon sprite for every <AppIcon>, so icons need no network request.
document.body.insertAdjacentHTML("afterbegin", spriteMarkup);

createApp(App).mount("#app");
