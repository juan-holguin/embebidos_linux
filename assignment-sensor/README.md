# assignment-sensor

## Prerrequisitos
- Go >= 1.18 (instalado para `make build`)
- systemd (sistema con systemd)
- sudo (para instalar el servicio)
- VS Code y GitHub Desktop (opcional)

## Clonar y compilar
```bash
git clone <TU_REPO_URL>
cd assignment-sensor
make build
# o: go build -o build/assignment-sensor ./src

# Assignment Sensor

Este proyecto implementa un programa en Go que simula un sensor.  
Incluye un servicio `systemd` para ejecutarlo como demonio y scripts de prueba automatizados.

---

## 🚀 Instrucciones de uso

### 1. Compilación
Para compilar el programa, ejecutar:
```bash
make

El binario se generará en:

build/assignment-sensor


Para limpiar los archivos compilados:

make clean

2. Ejecución manual

ejecutar el binario directamente:

./build/assignment-sensor


Los registros se almacenan en:

/tmp/assignment_sensor.log

3. Uso con systemd

Copiar el archivo del servicio:

sudo cp systemd/assignment-sensor.service /etc/systemd/system/


Recargar los servicios:

sudo systemctl daemon-reload


Iniciar el servicio:

sudo systemctl start assignment-sensor


Revisar su estado:

sudo systemctl status assignment-sensor


Ver los logs:

tail -f /tmp/assignment_sensor.log

4. Ejecución de pruebas

Este proyecto incluye pruebas automatizadas en tests/.

Ejecutar:

make test


Esto correrá:

happy_path.sh ✅

failure_path.sh ❌

y validará el comportamiento del servicio.

📂 Estructura del proyecto
assignment-sensor/
├── src/                   # Código fuente en Go
├── tests/                 # Scripts de prueba
│   ├── happy_path.sh
│   └── failure_path.sh
├── systemd/               # Archivos de servicio
├── Makefile               # Reglas de compilación
├── README.md              # Este documento
└── reflection.md          # Reflexión personal
