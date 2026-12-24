const comparisonRows = [
  { feature: "logical", isSupportedOnDesktop: true },
  { feature: "schedule", isSupportedOnDesktop: true },
  { feature: "retention", isSupportedOnDesktop: true },
  { feature: "multiple", isSupportedOnDesktop: true },
  { feature: "encryption", isSupportedOnDesktop: true },
  { feature: "notifications", isSupportedOnDesktop: true },
  { feature: "physical", isSupportedOnDesktop: false },
  { feature: "verification", isSupportedOnDesktop: false },
  { feature: "team", isSupportedOnDesktop: false },
] as const;

type ComparisonFeature = (typeof comparisonRows)[number]["feature"];
type ComparisonLabels = Record<ComparisonFeature | "title" | "feature" | "yes" | "no", string>;

export function InstallationComparison({ labels }: { labels: ComparisonLabels }) {
  return (
    <section className="my-12">
      <h2 id="desktop-vs-server" className="mb-6 text-2xl font-semibold tracking-tight sm:text-3xl">
        {labels.title}
      </h2>
      <div className="overflow-hidden rounded-lg border border-[#303030]">
        <table
          aria-labelledby="desktop-vs-server"
          className="w-full table-fixed bg-[#141414] text-left text-sm text-[#d9d9d9] [&_td]:p-2 [&_th]:p-2 [&_tr>*+*]:border-l [&_tr>*+*]:border-[#303030]"
        >
          <thead className="bg-[#1d1d1d] leading-6 [&_th]:font-semibold">
            <tr>
              <th scope="col" className="wrap-anywhere">
                {labels.feature}
              </th>
              <th scope="col" className="w-16 text-center sm:w-1/5">
                Server
              </th>
              <th scope="col" className="w-[4.5rem] text-center sm:w-1/5">
                Desktop
              </th>
            </tr>
          </thead>
          <tbody className="[&_td]:text-center">
            {comparisonRows.map(({ feature, isSupportedOnDesktop }) => (
              <tr key={feature} className="border-t border-[#303030]">
                <th scope="row" className="font-normal wrap-anywhere">
                  {labels[feature]}
                </th>
                <td>
                  <span aria-hidden="true">✅</span>
                  <span className="sr-only">{labels.yes}</span>
                </td>
                <td>
                  <span aria-hidden="true">{isSupportedOnDesktop ? "✅" : "❌"}</span>
                  <span className="sr-only">{isSupportedOnDesktop ? labels.yes : labels.no}</span>
                </td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>
    </section>
  );
}
