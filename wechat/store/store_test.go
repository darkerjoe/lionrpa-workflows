// +----------------------------------------------------------------------
// | LionRPA Workflows
// +----------------------------------------------------------------------
// | Copyright (c) 2026 darkerjoe
// +----------------------------------------------------------------------
// | Licensed ( MIT )
// +----------------------------------------------------------------------
// | Description: wechat/store/store_test
// +----------------------------------------------------------------------
package store

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/darkerjoe/liongo-modules/browser"
	"github.com/darkerjoe/lionrpa/account"
	"github.com/darkerjoe/lionrpa/channel"
	"github.com/darkerjoe/lionrpa/engine"
	"github.com/darkerjoe/lionrpa/web"
	rpaflow "github.com/darkerjoe/lionrpa/workflow"
)

func TestStoreWorkflowMetadata(t *testing.T) {
	workflows := []rpaflow.Workflow{NewLeaders(), NewLeaderProducts(), NewMerchants(), NewAccounts(), NewSelectAccount(), NewLogin()}
	want := []string{"wechat.leaders.crawl", "wechat.leader_products.crawl", "wechat.merchants.crawl", "wechat.store.accounts", "wechat.store.select_account", "wechat.store.login"}
	for i, wf := range workflows {
		if wf.Name() != want[i] {
			t.Fatalf("Name() = %q, want %q", wf.Name(), want[i])
		}
		if !json.Valid(wf.InputSchema()) {
			t.Fatalf("%s input schema is invalid", wf.Name())
		}
		if wf.Description() == "" {
			t.Fatalf("%s description is empty", wf.Name())
		}
	}
}

func TestStoreInvalidInput(t *testing.T) {
	for _, wf := range []rpaflow.Workflow{NewLeaders(), NewLeaderProducts(), NewMerchants(), NewAccounts(), NewSelectAccount(), NewLogin()} {
		for _, input := range [][]byte{[]byte(`{`), []byte(`{}`)} {
			if _, err := wf.Run(context.Background(), nil, input); err == nil {
				t.Fatalf("%s.Run(%s) succeeded, want error", wf.Name(), input)
			}
		}
	}
	if _, err := NewLeadersWithOptions(LeadersOptions{}); err == nil {
		t.Fatal("empty leader options succeeded")
	}
}

func TestParseLeaderMetrics(t *testing.T) {
	text := `当前展示数据为2026-11-30 至 2026-12-29
实时
近7天
近30天
动销GMV
￥169,850.41
环比
13.36%
动销达人数
23
环比
130.00%
动销订单数
12,967
环比
52.61%
预估服务费
￥34,515.22
环比
42.21%
出单商品
商品信息
`
	got := parseLeaderMetrics(text)
	if got["dsGMV"] != 169850.41 || got["dsSales"] != 23.0 || got["dsOrder"] != 12967.0 || got["coverCharge"] != 34515.22 {
		t.Fatalf("metrics = %#v", got)
	}
	if _, exists := got["title"]; exists {
		t.Fatalf("unexpected title in metrics: %#v", got)
	}
	start, end := parsePeriodRange(text)
	if start != "2026-11-30" || end != "2026-12-29" {
		t.Fatalf("period = %q..%q", start, end)
	}
}

func TestParseNumberUnits(t *testing.T) {
	if value, ok := parseNumber("10.3万"); !ok || value != 103000 {
		t.Fatalf("parseNumber(10.3万) = %v, %v", value, ok)
	}
	if value, ok := parseCount("3万+"); !ok || value != 30000 {
		t.Fatalf("parseCount(3万+) = %v, %v", value, ok)
	}
}

func TestParseDurationDays(t *testing.T) {
	if days, ok := parseDurationDays("134天"); !ok || days != 134 {
		t.Fatalf("parseDurationDays(134天) = %d, %v", days, ok)
	}
	if days, ok := parseDurationDays("新店开张"); ok || days != 0 {
		t.Fatalf("parseDurationDays(新店开张) = %d, %v", days, ok)
	}
}

func TestMerchantCompletenessPartial(t *testing.T) {
	completeness := merchantCompleteness([]Fragment{
		{Name: "home", Status: "ok"},
		{Name: "shop_profile", Status: "failed", Error: "timeout"},
		{Name: "basic_info", Status: "ok"},
		{Name: "goods_list", Status: "ok"},
	})
	if completeness.Complete || len(completeness.Missing) != 1 || completeness.Missing[0] != "shop_profile" {
		t.Fatalf("completeness = %#v", completeness)
	}
	if len(completeness.Succeeded) != 3 {
		t.Fatalf("succeeded = %#v", completeness.Succeeded)
	}
}

func TestStoreWorkflowsWithMockPages(t *testing.T) {
	server := newStoreMockServer(t)
	chrome := testChromePath(t)
	ctx := context.Background()
	store, err := account.NewFileStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewFileStore: %v", err)
	}
	t.Cleanup(func() { _ = store.Close() })
	leader, err := store.Create(ctx, account.CreateInput{
		ConsumerID: "store-test", Platform: "wechat", Product: "store-agency", Label: "test-leader",
	})
	if err != nil {
		t.Fatalf("create leader account: %v", err)
	}
	merchant, err := store.Create(ctx, account.CreateInput{
		ConsumerID: "store-test", Platform: "wechat", Product: "store-shop", Label: "test-merchant",
	})
	if err != nil {
		t.Fatalf("create merchant account: %v", err)
	}

	manager, err := browser.NewManager(browser.ManagerOptions{
		ExecutablePath:      chrome,
		AutoDownloadBrowser: false,
		UserDataRoot:        t.TempDir(),
		Headless:            true,
		NoSandbox:           true,
		MaxWorkers:          1,
	})
	if err != nil {
		t.Fatalf("NewManager: %v", err)
	}
	t.Cleanup(func() { _ = manager.Close() })
	accountManager, err := web.LoadAccounts(ctx, store, manager)
	if err != nil {
		t.Fatalf("web.LoadAccounts: %v", err)
	}
	webChannel, err := web.New(manager, web.Options{Accounts: accountManager})
	if err != nil {
		t.Fatalf("web.New: %v", err)
	}

	common := CommonOptions{
		ChannelName:      "web",
		ShadowHost:       "micro-app",
		UITimeout:        10 * time.Second,
		LoginWait:        200 * time.Millisecond,
		PollInterval:     20 * time.Millisecond,
		CookiePersistTTL: 24 * time.Hour,
	}
	leaders, err := NewLeadersWithOptions(LeadersOptions{
		Common:         common,
		LoginURL:       server.URL + "/ec-agency/",
		DataURL:        server.URL + "/ec-agency/data/home",
		PeriodTabLabel: "近30天",
		LoginCookie:    "mcn_magic",
	})
	if err != nil {
		t.Fatalf("NewLeadersWithOptions: %v", err)
	}
	products, err := NewLeaderProductsWithOptions(LeaderProductsOptions{
		Common:           common,
		LoginURL:         server.URL + "/ec-agency/",
		DataURL:          server.URL + "/ec-agency/goods/pool/target-goods",
		SupplyTabLabel:   "商家供货",
		LoginCookie:      "mcn_magic",
		ListPath:         "/shop-faas/mmecfindermcnnode/hs/listHeadSupplierExclusiveSpuItems?token=&lang=zh_CN",
		ExclusiveSource:  1,
		CredentialCookie: "mcn_magic",
		CredentialHeader: "mcn_magic",
		MaxPages:         10,
		DefaultMaxItems:  10,
		MaxAllowedItems:  20,
	})
	if err != nil {
		t.Fatalf("NewLeaderProductsWithOptions: %v", err)
	}
	merchants, err := NewMerchantsWithOptions(MerchantsOptions{
		Common:        common,
		LoginURL:      server.URL + "/shop/login",
		HomeURL:       server.URL + "/shop/home",
		ProfileURL:    server.URL + "/shop/setting/profile",
		BasicInfoURL:  server.URL + "/shop/setting/home",
		GoodsURL:      server.URL + "/shop/goods/list",
		LoginCookie:   "biz_magic",
		GoodsPageSize: 50,
		MaxGoodsPages: 100,
		GoodsSettle:   100 * time.Millisecond,
	})
	if err != nil {
		t.Fatalf("NewMerchantsWithOptions: %v", err)
	}
	accounts, err := NewAccountsWithOptions(AccountsOptions{
		Common:           common,
		LoginURL:         server.URL + "/shop/login",
		HomeURL:          server.URL + "/shop/home",
		LoginCookie:      "biz_magic",
		SwitchListPath:   "/shop-faas/mmecnodelogin/session/getShopSwitchList?token=&lang=zh_CN",
		CredentialCookie: "biz_magic",
		CredentialHeader: "biz_magic",
	})
	if err != nil {
		t.Fatalf("NewAccountsWithOptions: %v", err)
	}
	eng, err := engine.New(engine.Options{
		Channels:  []channel.Channel{webChannel},
		Workflows: []rpaflow.Workflow{leaders, products, merchants, accounts},
	})
	if err != nil {
		t.Fatalf("engine.New: %v", err)
	}

	run := func(workflow, accountID string, input any) json.RawMessage {
		t.Helper()
		raw, err := json.Marshal(input)
		if err != nil {
			t.Fatalf("marshal input: %v", err)
		}
		result, err := eng.Run(ctx, workflow, raw)
		if err != nil {
			t.Fatalf("%s: %v", workflow, err)
		}
		if result.Status != rpaflow.StatusSucceeded {
			t.Fatalf("%s status = %q", workflow, result.Status)
		}
		return result.Output
	}

	var leaderOutput Envelope
	if err := json.Unmarshal(run(leaders.Name(), leader.ID, map[string]string{"account_id": leader.ID}), &leaderOutput); err != nil {
		t.Fatalf("decode leader output: %v", err)
	}
	if leaderOutput.CaptureID == "" || leaderOutput.WorkflowVersion != "0.1.2" || leaderOutput.SchemaVersion != "v0.2" {
		t.Fatalf("leader metadata = %q %q %q", leaderOutput.CaptureID, leaderOutput.WorkflowVersion, leaderOutput.SchemaVersion)
	}
	if leaderOutput.Period != "近30天" || leaderOutput.PeriodStart != "2026-11-30" || leaderOutput.PeriodEnd != "2026-12-29" {
		t.Fatalf("leader period = %q %q..%q", leaderOutput.Period, leaderOutput.PeriodStart, leaderOutput.PeriodEnd)
	}
	if len(leaderOutput.Records) != 1 || leaderOutput.Records[0]["title"] != "测试团长" ||
		leaderOutput.Records[0]["uid"] != "wx_test_agency" ||
		leaderOutput.Records[0]["dsGMV"] != 100.5 || leaderOutput.Records[0]["dsSales"] != 3.0 {
		t.Fatalf("leader records = %#v", leaderOutput.Records)
	}

	var productOutput Envelope
	if err := json.Unmarshal(run(products.Name(), leader.ID, map[string]any{"account_id": leader.ID, "max_items": 1}), &productOutput); err != nil {
		t.Fatalf("decode product output: %v", err)
	}
	if productOutput.CaptureID == "" || productOutput.WorkflowVersion != "0.3.0" {
		t.Fatalf("product metadata = %q %q", productOutput.CaptureID, productOutput.WorkflowVersion)
	}
	if productOutput.VisibleCount != 2 || productOutput.TotalCount != 2 || !productOutput.Truncated || len(productOutput.Records) != 1 {
		t.Fatalf("product counts = visible %d total %d truncated %v records %d", productOutput.VisibleCount, productOutput.TotalCount, productOutput.Truncated, len(productOutput.Records))
	}
	first := productOutput.Records[0]
	if first["uid"] != "10000000000001" || first["title"] != "测试商品A" || first["commissionRate"] != "50%" ||
		first["commissionType"] != "2" || first["monthlySales"] != "252" || first["price"] != 9.9 ||
		first["merchantId"] != "wx_test_shop" || first["leaderId"] != "wx_test_agency" ||
		first["finderCount"] != 16.0 || first["isBrandGoodProduct"] != 0.0 ||
		first["serviceFeeRate"] != "55%" || first["estimatedServiceFee"] != 5.44 {
		t.Fatalf("first product = %#v", first)
	}

	var merchantOutput Envelope
	if err := json.Unmarshal(run(merchants.Name(), merchant.ID, map[string]string{"account_id": merchant.ID}), &merchantOutput); err != nil {
		t.Fatalf("decode merchant output: %v", err)
	}
	if merchantOutput.CaptureID == "" || merchantOutput.WorkflowVersion != "0.4.0" || len(merchantOutput.Fragments) != 4 ||
		merchantOutput.Completeness == nil || !merchantOutput.Completeness.Complete {
		t.Fatalf("merchant metadata = %q %q fragments=%d completeness=%#v", merchantOutput.CaptureID, merchantOutput.WorkflowVersion, len(merchantOutput.Fragments), merchantOutput.Completeness)
	}
	if len(merchantOutput.Records) != 1 {
		t.Fatalf("merchant records = %#v", merchantOutput.Records)
	}
	merchantRecord := merchantOutput.Records[0]
	if merchantRecord["title"] != "测试商家" || merchantRecord["experienceScore"] != "4.66" ||
		merchantRecord["salesVolume"] != 366.0 || merchantRecord["durationText"] != "新店开张" ||
		merchantRecord["isBrand"] != 0.0 || merchantRecord["productCount"] != 2.0 ||
		merchantRecord["singleSalesVolume"] != 100.0 || merchantRecord["singleEvaluation"] != 5.0 ||
		merchantRecord["uid"] != "wx_test_shop" || merchantRecord["logo"] != "https://example.test/logo.png" {
		t.Fatalf("merchant record = %#v", merchantRecord)
	}

	var accountsOutput Envelope
	if err := json.Unmarshal(run(accounts.Name(), merchant.ID, map[string]string{"account_id": merchant.ID}), &accountsOutput); err != nil {
		t.Fatalf("decode accounts output: %v", err)
	}
	if len(accountsOutput.Records) != 2 || accountsOutput.Records[0]["uid"] != "wx_test_shop" ||
		accountsOutput.Records[1]["uid"] != "wx_other" || accountsOutput.Records[0]["title"] != "测试商家" {
		t.Fatalf("accounts records = %#v", accountsOutput.Records)
	}
}

func newStoreMockServer(t *testing.T) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/ec-agency/", func(w http.ResponseWriter, _ *http.Request) {
		writeStorePage(w, "mcn_magic", "", `<h1>登录</h1>`, "")
	})
	mux.HandleFunc("/ec-agency/data/home", func(w http.ResponseWriter, _ *http.Request) {
		body := `
<div class="weui-desktop-tab"><ul>
  <li class="weui-desktop-tab__nav weui-desktop-tab__nav_current">实时</li>
  <li class="weui-desktop-tab__nav">近30天</li>
</ul></div>
<div id="period">当前展示数据为2026-12-01 至 2026-12-29</div>
<div>动销GMV</div><div>￥100.50</div><div>环比</div><div>1.00%</div>
<div>动销达人数</div><div>3</div><div>环比</div><div>2.00%</div>
<div>动销订单数</div><div>12</div><div>环比</div><div>0.00%</div>
<div>预估服务费</div><div>￥20.25</div><div>环比</div><div>1.00%</div>
<div>出单商品</div>`
		script := `window.__INITIAL_STATE__ = {accountInfo: {nickName: '测试团长'}, userInfo: {appid: 'wx_test_agency'}};
const navs = [...root.querySelectorAll('.weui-desktop-tab__nav')];
navs.forEach((li) => li.addEventListener('click', () => {
  navs.forEach((x) => x.classList.remove('weui-desktop-tab__nav_current'));
  li.classList.add('weui-desktop-tab__nav_current');
  if ((li.textContent || '').trim() === '近30天') {
    root.querySelector('#period').textContent = '当前展示数据为2026-11-30 至 2026-12-29';
  }
}));`
		writeStorePage(w, "mcn_magic", `<div class="account-alias">测试团长</div>`, body, script)
	})
	mux.HandleFunc("/shop-faas/mmecfindermcnnode/hs/listHeadSupplierExclusiveSpuItems", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("mcn_magic") != "test" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"exclusiveSpuItems":[
{"spu":{"id":"10000000000001","name":"测试商品A","icon":"https://example.test/a.png","price":{"sellingPrice":990},"sales":{"monthlySales":252,"cumulativeSales":4558,"goodEvaluationRatio":99591},"headSupplierItemLink":"test-link-a"},"promote":{"commission":{"commissionRate":0,"commission":0,"commissionType":1,"normalCommissionRatio":500000},"serviceFee":{"serviceFeeRate":550000,"serviceFee":544},"finderCount":16,"startTime":"5","endTime":"4294967290"},"shop":{"name":"测试商家","icon":"https://example.test/shop.png","appid":"wx_test_shop","shopScore":462,"serviceGuarantees":[{"desc":"包邮","flag":"7"}]},"headSupplier":{"name":"测试供货","appid":"wx_test_supplier"}},
{"spu":{"id":"10000000000002","name":"测试商品B","price":{"sellingPrice":2790},"sales":{"monthlySales":1601,"cumulativeSales":30477},"isBrandGoodProduct":0},"promote":{"commission":{"commissionRate":0,"commission":0,"commissionType":0,"normalCommissionRatio":10000},"serviceFee":{"serviceFeeRate":200000,"serviceFee":558},"finderCount":5,"startTime":"5","endTime":"4294967290"},"shop":{"name":"测试商家2","appid":"wx_test_shop2","serviceGuarantees":[]},"headSupplier":{"name":"测试供货","appid":"wx_test_supplier"}}
],"pageContextResp":{"total":2,"isLastPage":true,"pageContext":""}}`))
	})
	mux.HandleFunc("/ec-agency/goods/pool/target-goods", func(w http.ResponseWriter, _ *http.Request) {
		body := `
<div class="weui-desktop-tab product-tab"><ul>
  <li class="weui-desktop-tab__nav weui-desktop-tab__nav_current">商家供货</li>
  <li class="weui-desktop-tab__nav">机构供货</li>
</ul></div>
<div>商品</div><div>达人佣金率</div><div>服务费率</div><div>月销量</div><div>操作</div>
<table class="weui-desktop-table__core-table"><tbody>
<tr>
  <td>
    <div class="goods-wrp">
      <div class="goods-img" style="background-image: url('https://example.test/product-a.jpg');"></div>
      <div class="goods-title" title="测试商品A">测试商品A</div>
      <div class="guarantee-flag">包邮</div>
      <div>¥9.90</div>
      <div>测试商家</div>
      <div>已售卖 100</div>
      <div>推广时间 永久</div>
      <div>商品编码 10000000000001 复制</div>
      <div>预览</div>
    </div>
  </td>
  <td>机构自行分配佣金 达人选品公开佣金率50%</td>
  <td>55% 预估服务费 ¥5.44</td>
  <td>252</td>
</tr>
<tr>
  <td>
    <div class="goods-wrp">
      <div class="goods-img" style="background-image: url('https://example.test/product-b.jpg');"></div>
      <div class="goods-title" title="测试商品B">测试商品B</div>
      <div class="guarantee-flag">7天无理由</div>
      <div>¥19.90</div>
      <div>另一商家</div>
      <div>已售卖 20</div>
      <div>推广时间 2027-01-01</div>
      <div>商品编码 10000000000002 复制</div>
      <div>预览</div>
    </div>
  </td>
  <td>机构自行分配佣金 达人选品公开佣金率20%</td>
  <td>30% 预估服务费 ¥5.97</td>
  <td>7</td>
</tr>
</tbody></table>`
		writeStorePage(w, "mcn_magic", "", body, `window.__INITIAL_STATE__ = {accountInfo: {nickName: '测试团长'}, userInfo: {appid: 'wx_test_agency'}};`)
	})
	mux.HandleFunc("/shop/login", func(w http.ResponseWriter, _ *http.Request) {
		writeStorePage(w, "biz_magic", "", `<h1>登录</h1>`, "")
	})
	mux.HandleFunc("/shop/home", func(w http.ResponseWriter, _ *http.Request) {
		writeStorePage(w, "biz_magic", `<div class="shop-info-popover"><div class="max-two-line">测试商家</div></div>`, `<div>店铺体验分</div><div>4.66</div>`, "")
	})
	mux.HandleFunc("/shop/setting/profile", func(w http.ResponseWriter, _ *http.Request) {
		body := `<div>店铺管理店铺信息</div><div>测试商家</div>
<div>店铺体验分</div><div>4.66</div><div>中</div>
<div>已售</div><div>366</div>
<div>开店时长</div><div>新店开张</div>
<div>品牌认证</div><div>去申请品牌</div><div>去认证</div>`
		writeStorePage(w, "biz_magic", `<div class="shop-info-popover"><div class="max-two-line">测试商家</div></div>`, body, "")
	})
	mux.HandleFunc("/shop/setting/home", func(w http.ResponseWriter, _ *http.Request) {
		body := `<div>基础信息</div><div>账号信息</div><div>微信小店ID</div><div>wx_test_shop</div><img class="meta_pic" src="https://example.test/logo.png">`
		writeStorePage(w, "biz_magic", `<div class="shop-info-popover"><div class="max-two-line">测试商家</div></div>`, body, "")
	})
	mux.HandleFunc("/shop-faas/mmecnodelogin/session/getShopSwitchList", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("biz_magic") != "test" {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = w.Write([]byte(`{"code":200004,"msg":"biz magic invalid"}`))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"list":[{"appid":"wx_test_shop","nickname":"测试商家","headimgurl":"https://example.test/logo.png"},{"appid":"wx_other","nickname":"另一商家","headimgurl":"https://example.test/other.png"}]}`))
	})
	mux.HandleFunc("/shop/goods/list", func(w http.ResponseWriter, _ *http.Request) {
		body := `<div>商品列表</div><div>共2条</div>
<table class="weui-desktop-table__core-table"><tbody>
<tr><td><div class="goods_title_1" title="商品A">商品A</div><div>ID: 10000000000001</div><div>总销量</div><div>100</div><div>评价</div><div>5</div></td></tr>
<tr><td><div class="goods_title_1" title="商品B">商品B</div><div>ID: 10000000000002</div><div>总销量</div><div>20</div><div>评价</div><div>1</div></td></tr>
</tbody></table>`
		writeStorePage(w, "biz_magic", `<div class="shop-info-popover"><div class="max-two-line">测试商家</div></div>`, body, "")
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	return server
}

func writeStorePage(w http.ResponseWriter, cookieName, topHTML, bodyHTML, extraScript string) {
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "test", Path: "/"})
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	encodedBody, err := json.Marshal("<micro-app-body>" + bodyHTML + "</micro-app-body>")
	if err != nil {
		panic(err)
	}
	fmt.Fprintf(w, `<!doctype html><html><body>%s<micro-app></micro-app>
<script>
customElements.define('micro-app', class extends HTMLElement {
  connectedCallback() {
    const root = this.attachShadow({mode: 'open'});
    root.innerHTML = %s;
    %s
  }
});
</script></body></html>`, topHTML, encodedBody, extraScript)
}

func testChromePath(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("LIONGO_BROWSER_PATH"); path != "" {
		if _, err := os.Stat(path); err != nil {
			t.Fatalf("LIONGO_BROWSER_PATH: %v", err)
		}
		return path
	}
	for _, path := range []string{
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		"/usr/bin/google-chrome",
		"/usr/bin/google-chrome-stable",
		"/usr/bin/chromium",
		"/usr/bin/chromium-browser",
		"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	} {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
	}
	t.Skip("Chrome not available")
	return ""
}
