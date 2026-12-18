// Fixed-schema export from an operator's billing query. Monetary values stay in cents.
export function reconcile(text, account, findings) {
  const [header, ...lines] = text.trim().split(/\r?\n/);
  if (header !== "account,region,volume,month,usd" || !lines.length)
    throw Error("Expected account,region,volume,month,usd.");
  const months = new Set(),
    charges = new Map();
  for (const line of lines) {
    const [id, region, volume, month, usd, ...extra] = line.split(",");
    if (
      extra.length ||
      id !== account ||
      !/^\d{4}-(0[1-9]|1[0-2])$/.test(month) ||
      !/^\d{1,8}(\.\d{1,2})?$/.test(usd) ||
      !/^vol-[a-zA-Z0-9]+$/.test(volume) ||
      !/^[-a-z0-9]+$/.test(region)
    )
      throw Error("Check the selected account, month, volume and USD amounts.");
    const key = [region, volume, month].join("/");
    if (charges.has(key))
      throw Error("Duplicate volume charge. Aggregate by month first.");
    const [whole, fraction = ""] = usd.split(".");
    charges.set(key, Number(whole) * 100 + Number(fraction.padEnd(2, "0")));
    months.add(month);
  }
  if (months.size !== 2) throw Error("Provide exactly two billing months.");
  const [before, after] = [...months].sort();
  if (Date.parse(after + "-01") - Date.parse(before + "-01") > 31 * 86400000)
    throw Error("Use consecutive billing months.");
  if (!findings.length) throw Error("Select at least one volume.");
  let first = 0,
    last = 0;
  for (const f of findings) {
    const prefix = f.Region + "/" + f.Volume + "/";
    if (!charges.has(prefix + before) || !charges.has(prefix + after))
      throw Error(
        "Incomplete billing evidence. Include both months for every selected volume, even zero charges.",
      );
    first += charges.get(prefix + before);
    last += charges.get(prefix + after);
  }
  return { before, after, first, last, change: last - first };
}
