package main

import (
 "fmt"
 "net/http"
 "net"
 "log"
 "io"
 "encoding/json"
 "encoding/binary"
 "bytes"
 "strconv"
 "context"
 "time"
 "os/signal"
 "syscall"
)



type WeatherStation struct {
	Sensor  []SensorGroup `json:"Sensor"`
	Battery Battery       `json:"battery"`
}

type SensorGroup struct {
	Title string     `json:"title"`
	List  [][]string `json:"list"`
}

type Battery struct {
	Title string   `json:"title"`
	List  []string `json:"list"`
}

type WSMeasurements struct {
	// Indoor
	TempIndoor     float32 // TEMP_INDOOR (°F)
	HumidityIndoor uint8   // HUMIDITY_INDOOR (%)

	// Outdoor
	TempOutdoor     float32 // TEMP_OUTDOOR (°F)
	HumidityOutdoor uint8   // HUMIDITY_OUTDOOR (%)

	// Wind
	WindGustMaxDaily     float32 // WIND_GUST_MAX_DAILY (mph)
	WindSpeed            float32 // WIND_SPEED (mph)
	WindGust             float32 // WIND_GUST (mph)
	WindDirection        uint16  // WIND_DIRECTION (°)
	WindSpeedAvg2Min     float32 // WIND_SPEED_AVG_2MIN (mph)
	WindDirectionAvg2Min uint16  // WIND_DIRECTION_AVG_2MIN (°)
	WindSpeedAvg10Min    float32 // WIND_SPEED_AVG_10MIN (mph)
	WindDirectionAvg10Min uint16 // WIND_DIRECTION_AVG_10MIN (°)
}


func startup() (*http.Client,net.Conn) {
    conn, err := net.Dial("udp", "127.0.0.1:20326")
	    if err != nil {
	    	log.Fatalln(err)
	    }
    return &http.Client{},conn
}



func interval(client *http.Client, conn net.Conn){
    resp, err := client.Get("http://192.168.5.1/client?command=record")
    if err != nil {
        log.Fatalln(err)
    }
    defer resp.Body.Close()
    body, err := io.ReadAll(resp.Body)
    if err != nil {
        log.Fatalln(err)
    }
    fmt.Println(string(body))
    var ws WeatherStation
    err = json.Unmarshal(body, &ws)
    if err != nil {
        log.Fatalf("Error parsing JSON: %v", err)
    }
    var m WSMeasurements
    var f float64
    var u uint64

     // Indoor
	if f, err = strconv.ParseFloat(ws.Sensor[0].List[0][1], 32); err != nil {
		log.Fatalf("TEMP_INDOOR: %v", err)
	}
	m.TempIndoor = float32(f)

	if u, err = strconv.ParseUint(ws.Sensor[0].List[1][1], 10, 8); err != nil {
		log.Fatalf("HUMIDITY_INDOOR: %v", err)
	}
	m.HumidityIndoor = uint8(u)

	// Outdoor
	if f, err = strconv.ParseFloat(ws.Sensor[1].List[0][1], 32); err != nil {
		log.Fatalf("TEMP_OUTDOOR: %v", err)
	}
	m.TempOutdoor = float32(f)

	if u, err = strconv.ParseUint(ws.Sensor[1].List[1][1], 10, 8); err != nil {
		log.Fatalf("HUMIDITY_OUTDOOR: %v", err)
	}
	m.HumidityOutdoor = uint8(u)

	// Wind
	if f, err = strconv.ParseFloat(ws.Sensor[2].List[0][1], 32); err != nil {
		log.Fatalf("WIND_GUST_MAX_DAILY: %v", err)
	}
	m.WindGustMaxDaily = float32(f)

	if f, err = strconv.ParseFloat(ws.Sensor[2].List[1][1], 32); err != nil {
		log.Fatalf("WIND_SPEED: %v", err)
	}
	m.WindSpeed = float32(f)

	if f, err = strconv.ParseFloat(ws.Sensor[2].List[2][1], 32); err != nil {
		log.Fatalf("WIND_GUST: %v", err)
	}
	m.WindGust = float32(f)

	if u, err = strconv.ParseUint(ws.Sensor[2].List[3][1], 10, 16); err != nil {
		log.Fatalf("WIND_DIRECTION: %v", err)
	}
	m.WindDirection = uint16(u)

	if f, err = strconv.ParseFloat(ws.Sensor[2].List[4][1], 32); err != nil {
		log.Fatalf("WIND_SPEED_AVG_2MIN: %v", err)
	}
	m.WindSpeedAvg2Min = float32(f)

	if u, err = strconv.ParseUint(ws.Sensor[2].List[5][1], 10, 16); err != nil {
		log.Fatalf("WIND_DIRECTION_AVG_2MIN: %v", err)
	}
	m.WindDirectionAvg2Min = uint16(u)

	if f, err = strconv.ParseFloat(ws.Sensor[2].List[6][1], 32); err != nil {
		log.Fatalf("WIND_SPEED_AVG_10MIN: %v", err)
	}
	m.WindSpeedAvg10Min = float32(f)

	if u, err = strconv.ParseUint(ws.Sensor[2].List[7][1], 10, 16); err != nil {
		log.Fatalf("WIND_DIRECTION_AVG_10MIN: %v", err)
	}
	m.WindDirectionAvg10Min = uint16(u)

    fmt.Println(m)
    buf := new(bytes.Buffer)
    err = binary.Write(buf, binary.LittleEndian, m)
    if err != nil {
         log.Fatalln(err)
    }
    fmt.Printf("%v\n", buf.Bytes())
    if _, err = conn.Write(buf.Bytes()); err != nil {
	    log.Fatalln(err)
    }
}


func main() {
    client,conn := startup()
    defer conn.Close()


	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()

    interval(client, conn)
	for {
		select {
		case <-ticker.C:
			interval(client, conn)
		case <-ctx.Done():
			fmt.Println("shutting down")
			return
		}
	}
}
