package v1

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/IceWhaleTech/CasaOS-Common/external"
	http2 "github.com/IceWhaleTech/CasaOS-Common/utils/http"
	"github.com/IceWhaleTech/CasaOS-Common/utils/jwt"
	"github.com/IceWhaleTech/CasaOS/common"
	"github.com/IceWhaleTech/CasaOS/model"
	"github.com/IceWhaleTech/CasaOS/pkg/config"
	"github.com/IceWhaleTech/CasaOS/pkg/utils"
	"github.com/IceWhaleTech/CasaOS/pkg/utils/common_err"
	"github.com/IceWhaleTech/CasaOS/pkg/utils/version"
	"github.com/IceWhaleTech/CasaOS/service"
	model2 "github.com/IceWhaleTech/CasaOS/service/model"
	"github.com/IceWhaleTech/CasaOS/types"
	"github.com/labstack/echo/v4"
)

// @Summary check version
// @Produce  application/json
// @Accept application/json
// @Tags sys
// @Security ApiKeyAuth
// @Success 200 {string} string "ok"
// @Router /sys/version/check [get]
func GetSystemCheckVersion(ctx echo.Context) error {
	latest, checkErr := service.MyService.Casa().GetCasaosVersion()
	need, version := version.IsNeedUpdate(latest)
	if need {
		installLog := model2.AppNotify{}
		installLog.State = 0
		installLog.Message = "New version " + version.Version + " is ready, ready to upgrade"
		installLog.Type = types.NOTIFY_TYPE_NEED_CONFIRM
		installLog.CreatedAt = strconv.FormatInt(time.Now().Unix(), 10)
		installLog.UpdatedAt = strconv.FormatInt(time.Now().Unix(), 10)
		installLog.Name = "CasaOS System"
		service.MyService.Notify().AddLog(installLog)
	}
	data := make(map[string]interface{}, 3)
	data["need_update"] = need
	data["version"] = version
	data["current_version"] = common.VERSION
	if checkErr != nil { // offline-safe: still a normal answer, with need_update=false
		data["check_error"] = "Could not check for updates: " + checkErr.Error()
	}
	return ctx.JSON(common_err.SUCCESS, model.Result{Success: common_err.SUCCESS, Message: common_err.GetMsg(common_err.SUCCESS), Data: data})
}

// Seams for tests.
var (
	updateIsAdmin = callerIsAdmin
	updateRunning = service.UpdateRunning
	updateStart   = service.StartUpdate
	updateLatest  = func() (model.Version, error) { return service.MyService.Casa().GetCasaosVersion() }
)

// userServiceHTTP talks to the local user-service. Its URL comes from the runtime dir, never from a request.
var userServiceHTTP = &http.Client{Timeout: 5 * time.Second}

// callerIsAdmin asks the user-service for the role of the authenticated caller. The JWT carries no role, and requests
// that skipped JWT (loopback, no token) carry no claims, so they are never admin.
func callerIsAdmin(ctx echo.Context) (bool, error) {
	claims, ok := ctx.Get("user").(*jwt.Claims)
	if !ok || claims == nil {
		return false, nil
	}
	addr, err := os.ReadFile(filepath.Join(config.CommonInfo.RuntimePath, external.UserServiceAddressFilename))
	if err != nil {
		return false, err
	}
	req, err := http.NewRequest(http.MethodGet, strings.TrimSpace(string(addr))+"/v1/users/current", nil)
	if err != nil {
		return false, err
	}
	// user_id is what the user-service trusts on loopback; it validates the token as well when it is not skipped.
	req.Header.Set("user_id", strconv.Itoa(claims.ID))
	req.Header.Set(echo.HeaderAuthorization, ctx.Request().Header.Get(echo.HeaderAuthorization))
	if req.Header.Get(echo.HeaderAuthorization) == "" {
		req.Header.Set(echo.HeaderAuthorization, ctx.QueryParam("token"))
	}
	resp, err := userServiceHTTP.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	var res struct {
		Data struct {
			ID   int    `json:"id"`
			Role string `json:"role"`
		} `json:"data"`
	}
	if resp.StatusCode != http.StatusOK || json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&res) != nil {
		return false, fmt.Errorf("user-service answered %d", resp.StatusCode)
	}
	return res.Data.ID == claims.ID && res.Data.Role == "admin", nil
}

func updateReply(ctx echo.Context, code int, msg string) error {
	return ctx.JSON(code, model.Result{Success: code, Message: msg})
}

// @Summary start a system update (admin only)
// @Produce  application/json
// @Accept application/json
// @Tags sys
// @Security ApiKeyAuth
// @Success 200 {string} string "ok"
// @Router /sys/update [post]
func SystemUpdate(ctx echo.Context) error {
	admin, err := updateIsAdmin(ctx)
	if err != nil {
		return updateReply(ctx, http.StatusServiceUnavailable, "Could not verify your role: "+err.Error())
	}
	if !admin {
		return updateReply(ctx, http.StatusForbidden, "Only an administrator can update the system")
	}
	if running, err := updateRunning(); err != nil {
		return updateReply(ctx, http.StatusInternalServerError, err.Error())
	} else if running {
		return updateReply(ctx, http.StatusConflict, "An update is already running")
	}
	latest, err := updateLatest()
	if err != nil {
		return updateReply(ctx, http.StatusBadGateway, "Could not check for updates: "+err.Error())
	}
	if need, _ := version.IsNeedUpdate(latest); !need {
		return updateReply(ctx, http.StatusOK, "Already up to date")
	}
	switch err := updateStart(); {
	case errors.Is(err, service.ErrUpdateRunning):
		return updateReply(ctx, http.StatusConflict, "An update is already running")
	case err != nil:
		return updateReply(ctx, http.StatusInternalServerError, "Could not start the update: "+err.Error())
	}
	return updateReply(ctx, http.StatusOK, "Update started; the page will sign you out when it is done")
}

// @Summary  get logs
// @Produce  application/json
// @Accept application/json
// @Tags sys
// @Security ApiKeyAuth
// @Success 200 {string} string "ok"
// @Router /sys/error/logs [get]
func GetCasaOSErrorLogs(ctx echo.Context) error {
	line, _ := strconv.Atoi(utils.DefaultQuery(ctx, "line", "100"))
	return ctx.JSON(common_err.SUCCESS, model.Result{Success: common_err.SUCCESS, Message: common_err.GetMsg(common_err.SUCCESS), Data: service.MyService.System().GetCasaOSLogs(line)})
}

// @Summary get system hardware info
// @Produce  application/json
// @Accept application/json
// @Tags sys
// @Security ApiKeyAuth
// @Success 200 {string} string "ok"
// @Router /sys/hardware/info [get]
func GetSystemHardwareInfo(ctx echo.Context) error {
	data := make(map[string]string, 1)
	data["drive_model"] = service.MyService.System().GetDeviceTree()
	data["arch"] = runtime.GOARCH

	if cpu := service.MyService.System().GetCpuInfo(); len(cpu) > 0 {
		return ctx.JSON(common_err.SUCCESS,
			model.Result{
				Success: common_err.SUCCESS,
				Message: common_err.GetMsg(common_err.SUCCESS),
				Data:    data,
			})
	}
	return nil
}

// @Summary system utilization
// @Produce  application/json
// @Accept application/json
// @Tags sys
// @Security ApiKeyAuth
// @Success 200 {string} string "ok"
// @Router /sys/utilization [get]
func GetSystemUtilization(ctx echo.Context) error {
	data := make(map[string]interface{})
	cpu := service.MyService.System().GetCpuPercent()
	num := service.MyService.System().GetCpuCoreNum()
	cpuModel := "arm"
	if cpu := service.MyService.System().GetCpuInfo(); len(cpu) > 0 {
		if strings.Count(strings.ToLower(strings.TrimSpace(cpu[0].ModelName)), "intel") > 0 {
			cpuModel = "intel"
		} else if strings.Count(strings.ToLower(strings.TrimSpace(cpu[0].ModelName)), "amd") > 0 {
			cpuModel = "amd"
		}
	}
	cpuData := make(map[string]interface{})
	cpuData["percent"] = cpu
	cpuData["num"] = num
	cpuData["temperature"] = service.MyService.System().GetCPUTemperature()
	cpuData["power"] = service.MyService.System().GetCPUPower()
	cpuData["model"] = cpuModel

	data["cpu"] = cpuData
	data["mem"] = service.MyService.System().GetMemInfo()

	// 拼装网络信息
	netList := service.MyService.System().GetNetInfo()
	newNet := []model.IOCountersStat{}
	nets := service.MyService.System().GetNet(true)
	for _, n := range netList {
		for _, netCardName := range nets {
			if n.Name == netCardName {
				item := model.IOCountersFromGopsutil(n)
				item.State = strings.TrimSpace(service.MyService.System().GetNetState(n.Name))
				item.Time = time.Now().Unix()
				newNet = append(newNet, item)
				break
			}
		}
	}

	data["net"] = newNet
	systemMap := service.MyService.Notify().GetSystemTempMap()
	systemMap.Range(func(key, value interface{}) bool {
		data[key.(string)] = value
		return true
	})
	return ctx.JSON(common_err.SUCCESS, model.Result{Success: common_err.SUCCESS, Message: common_err.GetMsg(common_err.SUCCESS), Data: data})
}

func GetSystemProxy(ctx echo.Context) error {
	url := ctx.QueryParam("url")
	resp, err := http2.Get(url, 30*time.Second)
	if err != nil {
		return ctx.JSON(http.StatusInternalServerError, model.Result{Success: common_err.SERVICE_ERROR, Message: err.Error()})
	}
	defer resp.Body.Close()
	for k, v := range ctx.Request().Header {
		ctx.Request().Header.Add(k, v[0])
	}
	rda, _ := ioutil.ReadAll(resp.Body)
	//	json.NewEncoder(c.Writer).Encode(json.RawMessage(string(rda)))
	// 响应状态码
	ctx.Response().Writer.WriteHeader(resp.StatusCode)
	// 复制转发的响应Body到响应Body
	io.Copy(ctx.Response().Writer, ioutil.NopCloser(bytes.NewBuffer(rda)))
	return nil
}

func PutSystemState(ctx echo.Context) error {
	state := ctx.Param("state")
	if strings.ToLower(state) == "off" {
		service.MyService.System().SystemShutdown()
	} else if strings.ToLower(state) == "restart" {
		service.MyService.System().SystemReboot()
	}
	return ctx.JSON(http.StatusOK, model.Result{Success: common_err.SUCCESS, Message: common_err.GetMsg(common_err.SUCCESS), Data: "The operation will be completed shortly."})
}
