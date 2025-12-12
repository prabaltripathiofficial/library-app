import {test, expect} from "@playwright/test"

test(("User can borrow a book and count should decrease"), async ({page})=>{
    await page.goto("http://localhost:3001");

    await expect(page.getByText('ABCD')).toBeVisible();
    await expect(page.getByText('Stock:3')).toBeVisible();

    await page.getByRole("button", {name: "Borrow me"}).first().click();
    await expect(page.getByText('Stock:2')).toBeVisible()

})