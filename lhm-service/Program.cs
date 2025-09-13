using System;
using System.Collections.Generic;
using System.Linq;
using System.Text.Json;
using System.Threading;
using System.Threading.Tasks;
using LibreHardwareMonitor.Hardware;
using Microsoft.AspNetCore.Builder;
using Microsoft.AspNetCore.Http;
using Microsoft.Extensions.DependencyInjection;
using Microsoft.Extensions.Hosting;

var builder = WebApplication.CreateBuilder(args);
builder.Services.AddSingleton<HardwareMonitor>();
builder.Services.AddCors(options =>
{
    options.AddDefaultPolicy(policy =>
    {
        policy.AllowAnyOrigin()
              .AllowAnyMethod()
              .AllowAnyHeader();
    });
});

var app = builder.Build();
var monitor = app.Services.GetRequiredService<HardwareMonitor>();

app.UseCors();

app.MapGet("/api/sensors", () => Results.Json(monitor.GetSnapshot()));

app.Urls.Add("http://localhost:8888");

app.MapGet("/api/stream", async (HttpContext context) =>
{
    context.Response.ContentType = "text/event-stream";
    context.Response.Headers.Append("Cache-Control", "no-cache");
    context.Response.Headers.Append("X-Accel-Buffering", "no");
    
    await foreach (var data in monitor.StreamData(context.RequestAborted))
    {
        var json = JsonSerializer.Serialize(data);
        await context.Response.WriteAsync($"data: {json}\n\n");
        await context.Response.Body.FlushAsync();
    }
});

await app.RunAsync();

public class HardwareMonitor : IDisposable
{
    private readonly Computer _computer;
    private readonly Timer _timer;
    private volatile SensorData _latestData = new();

    public HardwareMonitor()
    {
        _computer = new Computer
        {
            IsCpuEnabled = true,
            IsGpuEnabled = true,
            IsMemoryEnabled = true,
            IsMotherboardEnabled = true,
            IsStorageEnabled = true
        };
        _computer.Open();
        _timer = new Timer(_ => UpdateSensors(), null, 0, 1000);
    }

    private void UpdateSensors()
    {
        var data = new SensorData { Timestamp = DateTime.UtcNow };
        
        foreach (var hardware in _computer.Hardware)
        {
            hardware.Update();
            foreach (var subhardware in hardware.SubHardware)
                subhardware.Update();
            
            CollectSensors(hardware, data);
            foreach (var subhardware in hardware.SubHardware)
                CollectSensors(subhardware, data);
        }
        
        _latestData = data;
    }

    private void CollectSensors(IHardware hardware, SensorData data)
    {
        foreach (var sensor in hardware.Sensors)
        {
            if (!sensor.Value.HasValue) continue;
            
            var reading = new SensorReading
            {
                Hardware = hardware.Name,
                Name = sensor.Name,
                Type = sensor.SensorType.ToString(),
                Value = sensor.Value.Value,
                Unit = GetUnit(sensor.SensorType)
            };
            
            switch (sensor.SensorType)
            {
                case SensorType.Temperature:
                    data.Temperature.Add(reading);
                    break;
                case SensorType.Load:
                    data.Load.Add(reading);
                    break;
                case SensorType.Clock:
                    data.Clock.Add(reading);
                    break;
                case SensorType.Power:
                    data.Power.Add(reading);
                    break;
                case SensorType.Fan:
                    data.Fan.Add(reading);
                    break;
                case SensorType.Voltage:
                    data.Voltage.Add(reading);
                    break;
                case SensorType.Data:
                    data.Storage.Add(reading);
                    break;
            }
        }
    }

    private string GetUnit(SensorType type) => type switch
    {
        SensorType.Temperature => "°C",
        SensorType.Load => "%",
        SensorType.Clock => "MHz",
        SensorType.Power => "W",
        SensorType.Fan => "RPM",
        SensorType.Voltage => "V",
        SensorType.Data => "GB",
        _ => ""
    };

    public SensorData GetSnapshot() => _latestData;

    public async IAsyncEnumerable<SensorData> StreamData([System.Runtime.CompilerServices.EnumeratorCancellation] CancellationToken ct = default)
    {
        while (!ct.IsCancellationRequested)
        {
            yield return _latestData;
            await Task.Delay(1000, ct);
        }
    }

    public void Dispose()
    {
        _timer?.Dispose();
        _computer?.Close();
    }
}

public class SensorData
{
    public DateTime Timestamp { get; set; }
    public List<SensorReading> Temperature { get; set; } = new();
    public List<SensorReading> Load { get; set; } = new();
    public List<SensorReading> Clock { get; set; } = new();
    public List<SensorReading> Power { get; set; } = new();
    public List<SensorReading> Fan { get; set; } = new();
    public List<SensorReading> Voltage { get; set; } = new();
    public List<SensorReading> Storage { get; set; } = new();
}

public class SensorReading
{
    public string Hardware { get; set; } = "";
    public string Name { get; set; } = "";
    public string Type { get; set; } = "";
    public float Value { get; set; }
    public string Unit { get; set; } = "";
}
