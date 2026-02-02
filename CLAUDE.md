# Image Generator - Documentación Técnica

## Propósito
CLI para generar imágenes usando la API de WaveSpeed.ai.

## Stack Tecnológico
- **Lenguaje**: Go 1.21+
- **Configuración**: YAML
- **CLI Framework**: Cobra
- **API**: WaveSpeed.ai REST API

## Modelos Disponibles
- `wavespeed-ai/z-image/turbo` - Por defecto, más económico y rápido
- `wavespeed-ai/z-image/base` - Mayor calidad, más costoso

## API Endpoints
- **Generar**: POST `https://api.wavespeed.ai/api/v3/wavespeed-ai/z-image/{model}`
- **Resultado**: GET URL provista en `data.urls.get` de la respuesta inicial

## Estructura de Respuesta de la API

### Respuesta de Generación (POST)
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "task-id-here",
    "status": "created",
    "urls": {
      "get": "https://api.wavespeed.ai/api/v3/predictions/{id}/result"
    }
  }
}
```

### Respuesta de Polling (GET)
```json
{
  "code": 200,
  "message": "success",
  "data": {
    "id": "task-id",
    "status": "completed",
    "outputs": ["https://image-url.png"]
  }
}
```

## Flujo de Generación
1. Cliente envía prompt + tamaño a API
2. API responde con `data.id`, `data.status`, y `data.urls.get`
3. Cliente usa `data.urls.get` para hacer polling
4. Polling continúa hasta `data.status="completed"`
5. API retorna URLs de imágenes en `data.outputs[0]`
6. Cliente descarga imagen a output/

## Estructura de Código
- `main.go`: Entry point, CLI setup
- `internal/config/`: Carga de config.yaml
- `internal/api/`: Cliente HTTP de WaveSpeed
- `internal/downloader/`: Descarga de archivos

## Detalles de Implementación

### Formato de Tamaño
La API usa formato de tamaño como string "width*height" (no "x" ni "x")
Ejemplo: "1024*1024"

### Polling Strategy
- Máximo 60 intentos (2 minutos total)
- 2 segundos de espera entre intentos
- Estados posibles: "created", "pending", "processing", "completed", "failed"
- Usa la URL provista en `data.urls.get` en lugar de construir el endpoint

### Manejo de Errores
- Configuración faltante → Error claro con instrucciones
- API key inválida → Error 401 de autenticación
- Timeout → Error después de 2 minutos
- Error de generación → Mensaje de la API

### Nombres de Archivo
Formato: `image_YYYYMMDD_HHMMSS.{ext}`
- Extensión basada en el formato seleccionado (png, jpg, webp)
- Si existe conflicto, agrega contador: `image_YYYYMMDD_HHMMSS_1.{ext}`
