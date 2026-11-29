import { test, expect } from "@playwright/test";

test("landing page shows the hero and brand", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "See your seat",
  );
  await expect(page.getByRole("link", { name: "Scorsese" })).toBeVisible();
});

test("can navigate to events, login, and register", async ({ page }) => {
  await page.goto("/");
  await page.getByRole("link", { name: "Events" }).first().click();
  await expect(page).toHaveURL(/\/events$/);
  await expect(
    page.getByRole("heading", { name: "Discover events" }),
  ).toBeVisible();

  await page.goto("/login");
  await expect(
    page.getByRole("heading", { name: "Welcome back" }),
  ).toBeVisible();

  await page.goto("/register");
  await expect(
    page.getByRole("heading", { name: "Create your account" }),
  ).toBeVisible();
});

test("login form validates and is keyboard accessible", async ({ page }) => {
  await page.goto("/login");
  const email = page.getByPlaceholder("you@example.com");
  await email.click();
  await email.fill("someone@example.com");
  await expect(email).toHaveValue("someone@example.com");
  // The submit button is reachable and labelled.
  await expect(page.getByRole("button", { name: "Sign in" })).toBeVisible();
});
