# Gin Web Server

This package is a wrapper for gin.Engine, that is using `net/http`

## Middlewares

- Auth middleware
- Request logger middleware
- RequestID middleware

## Example

```go
func main() {
    logger.SetDebugLogger("kc_some_service", true)
    
    // create new alko server instance
    // provide configs for your server
    s := alko.New(alko.Configs{
        // generic config for a server
        RestConfig: rest.Config{
            Port:        5050,
            MetricsPort: 4040,
            IsDebug:     true,
            IsProfiling: false,
        },
        // config for engine
        GinConfig: alko.DefaultGinConfig,
        // advanced config for net/http server
            HTTPConfig: alko.HTTPConfig{
            ReadTimeout:       0,
            ReadHeaderTimeout: 0,
            WriteTimeout:      0,
            IdleTimeout:       0,
            MaxHeaderBytes:    0,
        },
        // request logger config
        LoggerMWConfig: logger.DebugConfig,
    })
    
    // init routes for hea
    s.InitMonitoringRoutes("service/api/v1/")
    
    s.Router().Get("/cheers", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{"Answer": "Cheers, mate 🍺"})
        return
    })
    
    s.Run(context.Background())
}
```
