const form = document.getElementById("credentials-form");
const apiKeyInput = document.getElementById("api-key");
const apiSecretInput = document.getElementById("api-secret");
const submitButton = document.getElementById("submit-button");
const signOutButton = document.getElementById("sign-out-button");
const status = document.getElementById("status");
const telegram = window.Telegram?.WebApp;

if (telegram) {
  telegram.ready();
  telegram.expand();
}

if (telegram?.initData) {
  submitButton.disabled = false;
  signOutButton.disabled = false;
  status.textContent = "Готово к подключению.";
} else {
  status.textContent = "Откройте Mini App через меню бота в Telegram.";
}

form.addEventListener("submit", async (event) => {
  event.preventDefault();

  if (!telegram?.initData) {
    status.textContent = "Данные Telegram недоступны. Откройте Mini App через меню бота.";
    return;
  }

  const apiKey = apiKeyInput.value.trim();
  const apiSecret = apiSecretInput.value.trim();
  if (!apiKey || !apiSecret) {
    status.textContent = "Заполните оба поля.";
    return;
  }

  submitButton.disabled = true;
  signOutButton.disabled = true;
  status.textContent = "Сохраняем ключи…";

  try {
    const response = await fetch("/sign-up", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({
        init_data: telegram.initData,
        binance_api_key: apiKey,
        binance_secret: apiSecret,
      }),
    });

    if (!response.ok) {
      status.textContent = response.status === 409
        ? "Аккаунт уже подключён."
        : "Не удалось сохранить ключи. Попробуйте ещё раз.";
      return;
    }

    form.reset();
    status.textContent = "Ключи сохранены.";
  } catch {
    status.textContent = "Нет соединения с сервером. Попробуйте ещё раз.";
  } finally {
    submitButton.disabled = false;
    signOutButton.disabled = false;
  }
});

signOutButton.addEventListener("click", async () => {
  if (!telegram?.initData) {
    status.textContent = "Данные Telegram недоступны. Откройте Mini App через меню бота.";
    return;
  }

  signOutButton.disabled = true;
  submitButton.disabled = true;
  status.textContent = "Отключаем Binance…";

  try {
    const response = await fetch("/sign-out", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ init_data: telegram.initData }),
    });

    if (!response.ok) {
      status.textContent = response.status === 404
        ? "Аккаунт ещё не подключён."
        : response.status === 401
          ? "Сессия Telegram истекла. Откройте Mini App заново."
        : "Не удалось отключить Binance. Попробуйте ещё раз.";
      return;
    }

    form.reset();
    status.textContent = "Binance отключён. Вы можете подключить новые ключи.";
  } catch {
    status.textContent = "Нет соединения с сервером. Попробуйте ещё раз.";
  } finally {
    signOutButton.disabled = false;
    submitButton.disabled = false;
  }
});
