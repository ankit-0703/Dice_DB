package server

import (
	"io"
	"log"
	"net"
	"strconv"

	"github.com/dice_db/config"
)

func readCommand(c net.Conn) (string,error){
	//This is to read max in shot is 521 byte
	// To allow input > 512 byte, then repeated read until
	// we get the EOF or designated delimiter

	var buf []byte = make([]byte, 512)

	n, err := c.Read(buf[:])
	if err != nil{
		return "", err
	}

	return string(buf[:n]),nil
}

func respond(cmd string, c net.Conn) error{
	if _,err := c.Write([]byte(cmd)); err != nil {
		return err
	}
	return nil
}

func RunSyncTCPServer(){
	log.Println("Starting a synchronous TCP server on", config.Host , config.Port)

	var con_clients int = 0

	lsnr, err := net.Listen("TCP", config.Host+":"+strconv.Itoa(config.Port))

	if err != nil {
		panic(err)
	}

	for {
		c,err := lsnr.Accept()
		if err != nil {
			panic(err)
		}

		// increment the number of concurrent clients

		con_clients+=1
		log.Println("Client connected to the address:", c.RemoteAddr(), "Current clients ", con_clients)

		for {
			//over the socket, continuously read the commands and print it out

			cmd, err := readCommand(c)

			if err != nil {
				c.Close()
				con_clients-=1
				log.Println("Disconnected",c.RemoteAddr(),"Current client: ", con_clients)
				if err == io.EOF {
					break
				}	
			log.Println("err",err)
			}
			log.Println("Command", cmd)
			if err = respond(cmd, c); err != nil {
				log.Print("err write: ", err)
			}
		}
	}
}

