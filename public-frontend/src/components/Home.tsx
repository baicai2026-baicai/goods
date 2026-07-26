import { useState } from "react";
import { Search, PlusCircle, ArrowRight } from "lucide-react";
import { api } from "../api";
import type { ProductSummary } from "../types";

export default function Home({
  onOpen,
  onContribute,
}: {
  onOpen: (id: string) => void;
  onContribute: () => void;
}) {
  const [q, setQ] = useState("");
  const [items, setItems] = useState<ProductSummary[]>([]);
  const [total, setTotal] = useState(0);
  const [searched, setSearched] = useState(false);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState("");

  async function run(term?: string, e?: React.FormEvent) {
    e?.preventDefault();
    const keyword = (term ?? q).trim();
    if (term !== undefined) setQ(term);
    setLoading(true);
    setError("");
    try {
      const res = await api.search(keyword, 1, 30);
      setItems(res.items);
      setTotal(res.total);
      setSearched(true);
    } catch (err) {
      setError(err instanceof Error ? err.message : "搜索失败");
    } finally {
      setLoading(false);
    }
  }

  return (
    <div className="animate-fade-up">
      <section
        className={`flex flex-col items-center px-4 text-center ${
          searched
            ? "pt-2 pb-6"
            : "min-h-[calc(100vh-12rem)] justify-center"
        }`}
      >
        <h1
          className={`font-medium tracking-tight text-gray-800 ${
            searched ? "text-3xl" : "text-6xl sm:text-7xl"
          }`}
        >
          天<span className="text-brand-600">工</span>
        </h1>

        <form
          onSubmit={(e) => run(undefined, e)}
          className="mx-auto mt-8 w-full max-w-xl"
        >
          <div className="flex items-center gap-3 rounded-full border border-gray-200 bg-white px-5 py-3 shadow-sm transition hover:shadow-md focus-within:shadow-md">
            <Search className="h-5 w-5 shrink-0 text-gray-400" />
            <input
              autoFocus
              value={q}
              onChange={(e) => setQ(e.target.value)}
              placeholder="搜索商品名称或条码"
              className="flex-1 bg-transparent outline-none"
            />
          </div>
          {!searched && (
            <div className="mt-8">
              <button
                type="submit"
                disabled={loading}
                className="rounded-md border border-gray-200 bg-gray-50 px-6 py-2.5 text-sm text-gray-700 transition hover:border-gray-300 hover:shadow-sm"
              >
                {loading ? "检索中…" : "检索"}
              </button>
            </div>
          )}
        </form>
      </section>

      {error && (
        <div className="mx-auto mt-6 max-w-2xl rounded-xl bg-red-50 px-4 py-2.5 text-sm text-red-700">
          {error}
        </div>
      )}

      {searched && (
        <div className="mt-8">
          <div className="mb-3 text-sm text-gray-500">
            共 <span className="font-semibold text-gray-700">{total}</span> 条结果
            {q ? `（关键词：${q}）` : ""}
          </div>
          {items.length === 0 ? (
            <div className="card p-10 text-center text-gray-500">
              <p>没有找到相关商品。</p>
              <button
                onClick={onContribute}
                className="mt-3 inline-flex items-center gap-1.5 font-medium text-brand-700 hover:underline"
              >
                <PlusCircle className="w-4 h-4" /> 你知道这个商品？去贡献档案
              </button>
            </div>
          ) : (
            <ul className="card divide-y divide-gray-100 overflow-hidden">
              {items.map((p) => (
                <li key={p.id}>
                  <button
                    onClick={() => onOpen(p.id)}
                    className="group flex w-full items-center justify-between gap-4 px-4 py-3.5 text-left transition hover:bg-brand-50/50"
                  >
                    <div className="min-w-0">
                      <div className="truncate font-medium text-gray-800 group-hover:text-brand-700">
                        {p.name}
                      </div>
                      <div className="mt-0.5 text-xs text-gray-500">
                        {p.brand || "未知品牌"}
                        {p.gtin ? ` · ${p.gtin}` : ""}
                      </div>
                    </div>
                    <div className="flex shrink-0 items-center gap-3">
                      <span className="text-right text-xs text-gray-400">
                        <span className="block">{p.category_path || ""}</span>
                        {p.country_of_origin ? (
                          <span className="block">产地：{p.country_of_origin}</span>
                        ) : null}
                      </span>
                      <ArrowRight className="h-4 w-4 text-gray-300 transition group-hover:translate-x-0.5 group-hover:text-brand-500" />
                    </div>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </div>
      )}
    </div>
  );
}
