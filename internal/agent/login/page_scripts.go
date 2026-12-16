package login

import "fmt"

const findFieldsFunction = `() => {
  const visible = (element) => !element.disabled && !element.readOnly && element.getClientRects().length > 0 && getComputedStyle(element).visibility !== "hidden";
  const describe = (element) => [element.name, element.id, element.placeholder, element.getAttribute("aria-label"), element.autocomplete].join(" ").toLowerCase();
  const typable = (element) => ["text", "email", "tel", "number", ""].includes(element.type);
  const inputs = [...document.querySelectorAll("input")].filter(visible);
  const password = inputs.find((element) => element.type === "password");
  const code = inputs.find((element) => typable(element) && (element.autocomplete === "one-time-code" || /otp|totp|2fa|mfa|one.?time|verification|security.?code|auth.?code|\bcode\b|\bpin\b/.test(describe(element))));
  const named = inputs.find((element) => typable(element) && element !== code && (/username|email/.test(element.autocomplete) || element.type === "email" || /user|login|email|identifier|account|phone/.test(describe(element))));
  const beforePassword = password ? inputs.filter((element) => typable(element) && element !== code && (element.compareDocumentPosition(password) & Node.DOCUMENT_POSITION_FOLLOWING)).pop() : undefined;
  return { username: named || beforePassword, password, code };
}`

const findFieldsScript = `((find) => {
  const fields = find();
  return { href: location.href, username: !!fields.username, usernameFilled: !!(fields.username && fields.username.value), password: !!fields.password, code: !!fields.code };
})(` + findFieldsFunction + `)`

const focusFieldTemplate = `((find, kind) => {
  const element = find()[kind];
  if (!element) return false;
  element.focus();
  element.select();
  return document.activeElement === element;
})(` + findFieldsFunction + `, %q)`

const submitScript = `((find) => {
  const fields = find();
  const last = fields.code || fields.password || fields.username;
  const form = last && last.form;
  if (!form) return false;
  const button = form.querySelector("button[type=submit], input[type=submit], button:not([type])");
  if (button) { button.click(); return true; }
  form.requestSubmit();
  return true;
})(` + findFieldsFunction + `)`

func focusFieldScript(kind string) string {
	return fmt.Sprintf(focusFieldTemplate, kind)
}
