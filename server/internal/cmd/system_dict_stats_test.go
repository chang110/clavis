package cmd

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"

	"github.com/chang110/clavis/internal/model"
)

func decodeDictTypeItem(t *testing.T, data json.RawMessage) model.DictTypeItem {
	t.Helper()
	var item model.DictTypeItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode dict type item %s: %v", data, err)
	}
	return item
}

func decodeDictTypeList(t *testing.T, data json.RawMessage) model.DictTypeListResult {
	t.Helper()
	var result model.DictTypeListResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode dict type list %s: %v", data, err)
	}
	return result
}

func listDictTypes(t *testing.T, base string, header map[string]string, query string) model.DictTypeListResult {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/dict-types"+query, nil, header)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("list dict types%s: status=%d res=%+v data=%s", query, status, res, res.Data)
	}
	return decodeDictTypeList(t, res.Data)
}

func findDictTypeByCode(types []*model.DictTypeItem, code string) *model.DictTypeItem {
	for _, item := range types {
		if item != nil && item.Code == code {
			return item
		}
	}
	return nil
}

func decodeDictDataItem(t *testing.T, data json.RawMessage) model.DictDataItem {
	t.Helper()
	var item model.DictDataItem
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode dict data item %s: %v", data, err)
	}
	return item
}

func decodeDictDataList(t *testing.T, data json.RawMessage) model.DictDataListResult {
	t.Helper()
	var result model.DictDataListResult
	if err := json.Unmarshal(data, &result); err != nil {
		t.Fatalf("decode dict data list %s: %v", data, err)
	}
	return result
}

func listDictData(t *testing.T, base string, header map[string]string, query string) model.DictDataListResult {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/dict-data"+query, nil, header)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("list dict data%s: status=%d res=%+v data=%s", query, status, res, res.Data)
	}
	return decodeDictDataList(t, res.Data)
}

func dictByType(t *testing.T, base string, header map[string]string, typeCode string) []*model.DictDataItem {
	t.Helper()
	status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/dicts/"+typeCode, nil, header)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("dict by type %s: status=%d res=%+v data=%s", typeCode, status, res, res.Data)
	}
	if strings.TrimSpace(string(res.Data)) == "null" {
		t.Fatalf("dict by type %s returned null, want array: %s", typeCode, res.Data)
	}
	var items []*model.DictDataItem
	if err := json.Unmarshal(res.Data, &items); err != nil {
		t.Fatalf("decode dict by type %s data %s: %v", typeCode, res.Data, err)
	}
	return items
}

func decodeStats(t *testing.T, data json.RawMessage) model.Stats {
	t.Helper()
	var item model.Stats
	if err := json.Unmarshal(data, &item); err != nil {
		t.Fatalf("decode stats %s: %v", data, err)
	}
	return item
}

func assertEmptyObjectData(t *testing.T, data json.RawMessage) {
	t.Helper()
	if strings.TrimSpace(string(data)) != "{}" {
		t.Fatalf("data = %s, want {}", data)
	}
}

func TestSystemDict(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	var priorityID int64
	var lowID, highID, offID int64

	t.Run("type list paging keyword and initial seed data", func(t *testing.T) {
		all := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100")
		if all.Page != 1 || all.PageSize != 100 || all.Total < 2 {
			t.Fatalf("unexpected dict type page metadata: %+v", all)
		}
		for i := 1; i < len(all.List); i++ {
			if all.List[i-1].Id < all.List[i].Id {
				t.Fatalf("dict types are not ordered by id desc: %d before %d", all.List[i-1].Id, all.List[i].Id)
			}
		}
		if findDictTypeByCode(all.List, "article_category") == nil || findDictTypeByCode(all.List, "common_status") == nil {
			t.Fatalf("seed dict types missing: %+v", all.List)
		}

		page := listDictTypes(t, base, adminHeader, "?page=1&pageSize=1")
		if page.Page != 1 || page.PageSize != 1 || len(page.List) != 1 || page.Total < 2 {
			t.Fatalf("dict type paging unexpected: %+v", page)
		}

		byKeyword := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&keyword=article")
		if byKeyword.Total != 1 || len(byKeyword.List) != 1 || byKeyword.List[0].Code != "article_category" {
			t.Fatalf("dict type keyword filter unexpected: %+v", byKeyword)
		}
		byName := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&keyword=%E7%8A%B6%E6%80%81")
		if byName.Total != 1 || len(byName.List) != 1 || byName.List[0].Code != "common_status" {
			t.Fatalf("dict type name keyword filter unexpected: %+v", byName)
		}
		enabled := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&status=1")
		if enabled.Total < 2 || findDictTypeByCode(enabled.List, "article_category") == nil {
			t.Fatalf("enabled dict type filter unexpected: %+v", enabled)
		}
		disabled := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&status=0")
		if findDictTypeByCode(disabled.List, "article_category") != nil {
			t.Fatalf("status=0 returned enabled seed type: %+v", disabled)
		}
	})

	t.Run("create type validation and duplicate code", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-types", map[string]any{
			"code": "priority", "name": "优先级", "remark": "测试字典",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("create dict type: status=%d res=%+v data=%s", status, res, res.Data)
		}
		created := decodeDictTypeItem(t, res.Data)
		if created.Id <= 0 || created.Code != "priority" || created.Name != "优先级" || created.Status != 1 || created.Remark != "测试字典" {
			t.Fatalf("created dict type unexpected: %+v", created)
		}
		priorityID = created.Id

		status, _, res = doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-types", map[string]any{
			"code": "priority", "name": "重复优先级",
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)
		if !strings.Contains(res.Message, "已存在") {
			t.Fatalf("duplicate dict code message = %q", res.Message)
		}

		invalidCases := []struct {
			name    string
			payload map[string]any
		}{
			{"missing code", map[string]any{"name": "无编码"}},
			{"blank code", map[string]any{"code": "   ", "name": "空白编码"}},
			{"missing name", map[string]any{"code": "no_name"}},
			{"blank name", map[string]any{"code": "blank_name", "name": "  "}},
			{"invalid status", map[string]any{"code": "bad_status", "name": "非法状态", "status": 2}},
			{"negative status", map[string]any{"code": "neg_status", "name": "非法状态", "status": -1}},
		}
		for _, tc := range invalidCases {
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-types", tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		found := findDictTypeByCode(listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&keyword=priority").List, "priority")
		if found == nil || found.Id != priorityID {
			t.Fatalf("created dict type not found by keyword: %+v", found)
		}
	})

	t.Run("data list filters, by type and create validations", func(t *testing.T) {
		createData := func(payload map[string]any) model.DictDataItem {
			t.Helper()
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-data", payload, adminHeader)
			if status != http.StatusOK || res.Code != 0 {
				t.Fatalf("create dict data payload=%v: status=%d res=%+v data=%s", payload, status, res, res.Data)
			}
			return decodeDictDataItem(t, res.Data)
		}

		low := createData(map[string]any{"typeCode": "priority", "label": "低", "value": "low", "sort": 1, "status": 1, "remark": "low"})
		high := createData(map[string]any{"typeCode": "priority", "label": "高", "value": "high", "sort": 2, "status": 1, "remark": "high"})
		off := createData(map[string]any{"typeCode": "priority", "label": "禁用项", "value": "off", "sort": 0, "status": 0, "remark": "off"})
		if low.Sort != 1 || high.Sort != 2 || off.Status != 0 || low.TypeCode != "priority" {
			t.Fatalf("created dict data unexpected: low=%+v high=%+v off=%+v", low, high, off)
		}
		lowID, highID, offID = low.Id, high.Id, off.Id

		all := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority")
		if all.Total != 3 || len(all.List) != 3 || all.Page != 1 || all.PageSize != 100 {
			t.Fatalf("dict data list unexpected: %+v", all)
		}
		wantOrder := []string{"off", "low", "high"}
		for i, want := range wantOrder {
			if all.List[i].Value != want {
				t.Fatalf("dict data order[%d] = %s, want %s (all=%+v)", i, all.List[i].Value, want, all.List)
			}
		}

		page := listDictData(t, base, adminHeader, "?page=1&pageSize=1&typeCode=priority")
		if page.Page != 1 || page.PageSize != 1 || len(page.List) != 1 || page.Total != 3 || page.List[0].Value != "off" {
			t.Fatalf("dict data paging unexpected: %+v", page)
		}
		byLabel := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority&keyword=%E9%AB%98")
		if byLabel.Total != 1 || len(byLabel.List) != 1 || byLabel.List[0].Value != "high" {
			t.Fatalf("dict data label keyword filter unexpected: %+v", byLabel)
		}
		byValue := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority&keyword=of")
		if byValue.Total != 1 || len(byValue.List) != 1 || byValue.List[0].Value != "off" {
			t.Fatalf("dict data value keyword filter unexpected: %+v", byValue)
		}
		disabled := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority&status=0")
		if disabled.Total != 1 || len(disabled.List) != 1 || disabled.List[0].Value != "off" {
			t.Fatalf("dict data status filter unexpected: %+v", disabled)
		}
		otherType := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=article_category")
		if otherType.Total != 3 || len(otherType.List) != 3 {
			t.Fatalf("seed dict data list unexpected: %+v", otherType)
		}

		public := dictByType(t, base, adminHeader, "priority")
		if len(public) != 2 || public[0].Value != "low" || public[1].Value != "high" {
			t.Fatalf("dict by type should return enabled data sorted: %+v", public)
		}

		invalidCases := []struct {
			name    string
			payload map[string]any
		}{
			{"missing type code", map[string]any{"label": "无类型", "value": "v1"}},
			{"nonexistent type code", map[string]any{"typeCode": "no_such_type", "label": "无类型", "value": "v1"}},
			{"missing label", map[string]any{"typeCode": "priority", "value": "v1"}},
			{"blank label", map[string]any{"typeCode": "priority", "label": "   ", "value": "v1"}},
			{"missing value", map[string]any{"typeCode": "priority", "label": "无值"}},
			{"blank value", map[string]any{"typeCode": "priority", "label": "无值", "value": "  "}},
			{"invalid status", map[string]any{"typeCode": "priority", "label": "非法状态", "value": "v2", "status": 2}},
		}
		for _, tc := range invalidCases {
			status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-data", tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/dict-data", map[string]any{
			"typeCode": "priority", "label": "重复值", "value": "low",
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)
		if !strings.Contains(res.Message, "已存在") {
			t.Fatalf("duplicate dict data message = %q", res.Message)
		}

		sameValueOtherType := createData(map[string]any{"typeCode": "article_category", "label": "复用值", "value": "low", "sort": 9})
		if sameValueOtherType.TypeCode != "article_category" || sameValueOtherType.Value != "low" {
			t.Fatalf("same value in other type unexpected: %+v", sameValueOtherType)
		}
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, sameValueOtherType.Id), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete probe dict data: status=%d res=%+v", status, res)
		}
		assertEmptyObjectData(t, res.Data)
	})

	t.Run("update type cascades code and status filtering", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), map[string]any{
			"code": "priority_level", "name": "优先级(更新)", "status": 1, "remark": "更新",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update dict type: status=%d res=%+v data=%s", status, res, res.Data)
		}
		updated := decodeDictTypeItem(t, res.Data)
		if updated.Code != "priority_level" || updated.Name != "优先级(更新)" || updated.Remark != "更新" || updated.Status != 1 {
			t.Fatalf("updated dict type unexpected: %+v", updated)
		}

		cascaded := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority_level")
		if cascaded.Total != 3 || len(cascaded.List) != 3 {
			t.Fatalf("dict data not cascaded to new type code: %+v", cascaded)
		}
		for _, item := range cascaded.List {
			if item.TypeCode != "priority_level" {
				t.Fatalf("dict data still has old type code: %+v", item)
			}
		}
		old := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority")
		if old.Total != 0 || len(old.List) != 0 {
			t.Fatalf("old type code still has dict data: %+v", old)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), map[string]any{
			"code": "article_category", "name": "冲突编码", "status": 1,
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)
		hasChineseMessage(t, res.Message)

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), map[string]any{
			"code": "priority_level", "name": "优先级(禁用)", "status": 0,
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("disable dict type: status=%d res=%+v data=%s", status, res, res.Data)
		}
		disabledList := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&status=0&keyword=priority")
		if disabledList.Total != 1 || len(disabledList.List) != 1 || disabledList.List[0].Code != "priority_level" {
			t.Fatalf("disabled type filter unexpected: %+v", disabledList)
		}
		enabledList := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&status=1&keyword=priority")
		if enabledList.Total != 0 {
			t.Fatalf("enabled type filter included disabled type: %+v", enabledList)
		}
		disabledPublic := dictByType(t, base, adminHeader, "priority_level")
		if len(disabledPublic) != 0 {
			t.Fatalf("disabled dict type should return empty array: %+v", disabledPublic)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), map[string]any{
			"code": "priority_level", "name": "优先级", "status": 1,
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("re-enable dict type: status=%d res=%+v data=%s", status, res, res.Data)
		}
		if got := dictByType(t, base, adminHeader, "priority_level"); len(got) != 2 {
			t.Fatalf("re-enabled dict type should return enabled data: %+v", got)
		}

		invalidPayloads := []struct {
			name    string
			payload map[string]any
		}{
			{"missing code", map[string]any{"name": "缺编码", "status": 1}},
			{"blank code", map[string]any{"code": "  ", "name": "空编码", "status": 1}},
			{"missing name", map[string]any{"code": "priority_level", "status": 1}},
			{"invalid status", map[string]any{"code": "priority_level", "name": "非法状态", "status": 2}},
		}
		for _, tc := range invalidPayloads {
			status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), tc.payload, adminHeader)
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}
		for _, method := range []string{http.MethodPut, http.MethodDelete} {
			payload := map[string]any(nil)
			if method == http.MethodPut {
				payload = map[string]any{"code": "no_such_type", "name": "不存在", "status": 1}
			}
			status, _, res := doSystemRequest(t, method, base+"/api/v1/system/dict-types/99999999", payload, adminHeader)
			assertAPIError(t, status, res, http.StatusNotFound, 40400)
		}
	})

	t.Run("update delete data and validations", func(t *testing.T) {
		status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, offID), map[string]any{
			"typeCode": "priority_level", "label": "启用项", "value": "on", "sort": 5, "status": 1, "remark": "updated",
		}, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("update dict data: status=%d res=%+v data=%s", status, res, res.Data)
		}
		updated := decodeDictDataItem(t, res.Data)
		if updated.TypeCode != "priority_level" || updated.Label != "启用项" || updated.Value != "on" ||
			updated.Sort != 5 || updated.Status != 1 || updated.Remark != "updated" {
			t.Fatalf("updated dict data unexpected: %+v", updated)
		}

		invalidCases := []struct {
			name    string
			id      int64
			payload map[string]any
		}{
			{"nonexistent type code", offID, map[string]any{"typeCode": "no_such_type", "label": "无类型", "value": "on", "status": 1}},
			{"missing label", offID, map[string]any{"typeCode": "priority_level", "value": "on", "status": 1}},
			{"blank value", offID, map[string]any{"typeCode": "priority_level", "label": "无值", "value": " ", "status": 1}},
			{"invalid status", offID, map[string]any{"typeCode": "priority_level", "label": "启用项", "value": "on", "status": 2}},
			{"missing data", int64(99999999), map[string]any{"typeCode": "priority_level", "label": "不存在", "value": "missing", "status": 1}},
		}
		for _, tc := range invalidCases {
			status, _, res := doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, tc.id), tc.payload, adminHeader)
			if tc.id == 99999999 {
				assertAPIError(t, status, res, http.StatusNotFound, 40400)
				continue
			}
			if status != http.StatusBadRequest || res.Code != 40000 {
				t.Fatalf("%s: status=%d res=%+v", tc.name, status, res)
			}
			hasChineseMessage(t, res.Message)
		}

		status, _, res = doSystemRequest(t, http.MethodPut, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, offID), map[string]any{
			"typeCode": "priority_level", "label": "重复值", "value": "low", "sort": 3, "status": 1,
		}, adminHeader)
		assertAPIError(t, status, res, http.StatusOK, 10000)
		hasChineseMessage(t, res.Message)

		public := dictByType(t, base, adminHeader, "priority_level")
		if len(public) != 3 || public[0].Value != "low" || public[1].Value != "high" || public[2].Value != "on" {
			t.Fatalf("dict by type order after update unexpected: %+v", public)
		}
		nonexistent := dictByType(t, base, adminHeader, "no_such_type")
		if len(nonexistent) != 0 {
			t.Fatalf("nonexistent dict type should return empty array: %+v", nonexistent)
		}

		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, offID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete dict data: status=%d res=%+v", status, res)
		}
		assertEmptyObjectData(t, res.Data)
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/dict-data/%d", base, offID), nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
		if after := listDictData(t, base, adminHeader, "?page=1&pageSize=100&typeCode=priority_level"); after.Total != 2 {
			t.Fatalf("deleted dict data still listed: %+v", after)
		}
	})

	t.Run("delete type cascades data", func(t *testing.T) {
		countBefore, err := g.DB().Model("cl_dict_data").Where("type_code", "priority_level").Count()
		if err != nil || countBefore != 2 {
			t.Fatalf("dict data count before type delete = %d, err=%v", countBefore, err)
		}
		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete dict type: status=%d res=%+v", status, res)
		}
		assertEmptyObjectData(t, res.Data)
		countAfter, err := g.DB().Model("cl_dict_data").Where("type_code", "priority_level").Count()
		if err != nil || countAfter != 0 {
			t.Fatalf("dict data not cascaded on type delete: count=%d err=%v", countAfter, err)
		}
		countType, err := g.DB().Model("cl_dict_type").Where("code", "priority_level").Count()
		if err != nil || countType != 0 {
			t.Fatalf("dict type row not deleted: count=%d err=%v", countType, err)
		}
		if left := listDictTypes(t, base, adminHeader, "?page=1&pageSize=100&keyword=priority"); left.Total != 0 {
			t.Fatalf("deleted dict type still listed: %+v", left)
		}
		if got := dictByType(t, base, adminHeader, "priority_level"); len(got) != 0 {
			t.Fatalf("deleted dict type should return empty array: %+v", got)
		}
		status, _, res = doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/dict-types/%d", base, priorityID), nil, adminHeader)
		assertAPIError(t, status, res, http.StatusNotFound, 40400)
		_ = lowID
		_ = highID
	})
}

func TestSystemStats(t *testing.T) {
	base := startProductionTestServer(t)
	adminAccess, _ := mustLogin(t, base, "admin", "123456")
	adminHeader := authHeader(adminAccess)

	getStats := func(header map[string]string) model.Stats {
		t.Helper()
		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/stats", nil, header)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("get stats: status=%d res=%+v data=%s", status, res, res.Data)
		}
		return decodeStats(t, res.Data)
	}

	// 先同步路由，确保 Task 8 的登录即可接口进入 cl_api 并完成默认角色绑定。
	status, _, res := doSystemRequest(t, http.MethodPost, base+"/api/v1/system/apis/sync", nil, adminHeader)
	if status != http.StatusOK || res.Code != 0 {
		t.Fatalf("sync apis: status=%d res=%+v", status, res)
	}

	baseline := getStats(adminHeader)
	if baseline.UserCount < 1 || baseline.RoleCount < 3 || baseline.MenuCount < 37 || baseline.ApiCount < 1 || baseline.ArticleCount < 3 {
		t.Fatalf("baseline stats look wrong: %+v", baseline)
	}

	t.Run("counts track users and exclude soft deleted users and articles", func(t *testing.T) {
		username := fmt.Sprintf("t8_stats_%d", time.Now().UnixNano()%1000000000)
		createdUser := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{roleIDByCode(t, "user")})
		afterUser := getStats(adminHeader)
		if afterUser.UserCount != baseline.UserCount+1 || afterUser.RoleCount != baseline.RoleCount ||
			afterUser.MenuCount != baseline.MenuCount || afterUser.ApiCount != baseline.ApiCount {
			t.Fatalf("user stats delta unexpected: baseline=%+v after=%+v", baseline, afterUser)
		}

		title := fmt.Sprintf("Task8 统计文章 %d", time.Now().UnixNano())
		liveRes, err := g.DB().Model("cl_example_article").Data(g.Map{
			"title": title, "category": "tech", "status": 1, "author": "tester", "content": "content",
		}).Insert()
		if err != nil {
			t.Fatalf("insert live article: %v", err)
		}
		liveID, _ := liveRes.LastInsertId()
		deletedRes, err := g.DB().Model("cl_example_article").Data(g.Map{
			"title": title + " (已删除)", "category": "tech", "status": 1, "author": "tester", "content": "content",
			"deleted_at": gtime.Now(),
		}).Insert()
		if err != nil {
			t.Fatalf("insert soft-deleted article: %v", err)
		}
		deletedID, _ := deletedRes.LastInsertId()
		t.Cleanup(func() {
			_, _ = g.DB().Model("cl_example_article").Unscoped().WhereIn("id", []int64{liveID, deletedID}).Delete()
		})

		afterArticle := getStats(adminHeader)
		if afterArticle.ArticleCount != baseline.ArticleCount+1 || afterArticle.UserCount != baseline.UserCount+1 {
			t.Fatalf("article stats delta unexpected: baseline=%+v after=%+v", baseline, afterArticle)
		}

		if _, err := g.DB().Model("cl_example_article").Where("id", liveID).Data(g.Map{"deleted_at": gtime.Now()}).Update(); err != nil {
			t.Fatalf("soft delete live article: %v", err)
		}
		afterSoftDelete := getStats(adminHeader)
		if afterSoftDelete.ArticleCount != baseline.ArticleCount {
			t.Fatalf("soft-deleted article still counted: baseline=%+v after=%+v", baseline, afterSoftDelete)
		}

		status, _, res := doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, createdUser.Id), nil, adminHeader)
		if status != http.StatusOK || res.Code != 0 {
			t.Fatalf("delete stats user: status=%d res=%+v", status, res)
		}
		afterUserDelete := getStats(adminHeader)
		if afterUserDelete.UserCount != baseline.UserCount {
			t.Fatalf("soft-deleted user still counted: baseline=%+v after=%+v", baseline, afterUserDelete)
		}
	})

	t.Run("login-only access for stats and dicts by type", func(t *testing.T) {
		username := fmt.Sprintf("t8_access_%d", time.Now().UnixNano()%1000000000)
		createdUser := mustCreateUser(t, base, adminAccess, username, "secret123", []int64{roleIDByCode(t, "user")})
		t.Cleanup(func() {
			doSystemRequest(t, http.MethodDelete, fmt.Sprintf("%s/api/v1/system/users/%d", base, createdUser.Id), nil, adminHeader)
		})
		userAccess, _ := mustLogin(t, base, username, "secret123")
		userHeader := authHeader(userAccess)

		stats := getStats(userHeader)
		if stats.UserCount < 1 || stats.RoleCount < 3 || stats.MenuCount < 37 {
			t.Fatalf("user-role stats unexpected: %+v", stats)
		}

		items := dictByType(t, base, userHeader, "article_category")
		if len(items) != 3 || items[0].Value != "tech" || items[1].Value != "product" || items[2].Value != "essay" {
			t.Fatalf("user-role dict by type unexpected: %+v", items)
		}
		for _, item := range items {
			if item.Status != 1 {
				t.Fatalf("dict by type returned disabled data: %+v", item)
			}
		}
		if none := dictByType(t, base, userHeader, "no_such_type"); len(none) != 0 {
			t.Fatalf("user-role nonexistent type should return empty array: %+v", none)
		}

		status, _, res := doSystemRequest(t, http.MethodGet, base+"/api/v1/system/dict-types", nil, userHeader)
		assertAPIError(t, status, res, http.StatusForbidden, 40300)

		for _, path := range []string{"/api/v1/system/stats", "/api/v1/system/dicts/article_category"} {
			status, _, res := doSystemRequest(t, http.MethodGet, base+path, nil, nil)
			assertAPIError(t, status, res, http.StatusUnauthorized, 40100)
		}
	})
}
