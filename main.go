package main

import (
	"context"
	"fmt"
	"log"
//	"os"
	"strings"
	"time"
	"encoding/json"
	"encoding/base64"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/cdproto/network"
)

const (
	remoteWS = "ws://127.0.0.1:9222"
	urlFilter = "/v2/trackManifests/"
	timeoutSec = 3000
	prefix = "data:application/dash+xml;base64,"
)


type Resp struct {
	Data struct {
		Attributes struct {
			Uri string `json:"uri"`
		} `json:"attributes`
	} `json:"data"`
}


func main() {
	allocCtx , cancel := chromedp.NewRemoteAllocator(context.Background(), remoteWS)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, timeoutSec*time.Second)
	defer cancel()

	if err := chromedp.Run(ctx,
		network.Enable(),
		chromedp.Navigate("https://tidal.com")); err != nil {
		log.Fatal(err)
	}

	chromedp.ListenTarget(ctx, func(ev any) {
		if resp, ok := ev.(*network.EventResponseReceived); ok {
			if strings.Contains(resp.Response.URL, urlFilter) {
				//fmt.Println("Found:", resp.Response.URL)
				go getResponseBody(ctx, resp.RequestID, resp.Response.URL)

			}
		}
	})


	fmt.Println("Something good about to happen")

	<-ctx.Done()
	fmt.Println("Finished!")
}

func getResponseBody(ctx context.Context, requestID network.RequestID, url string) {
	var body []byte
	err := chromedp.Run(ctx,
	    chromedp.ActionFunc(func (c context.Context) error {
		    var err error
		    body, err = network.GetResponseBody(requestID).Do(c)
		    return err
	    }),
    )
    
    if err != nil {
	    log.Printf("Error: %v\n", err)
	    return
    }
	//fmt.Println("Body:", string(body))

	// lets carve manifest
	var r Resp 
	if err := json.Unmarshal(body, &r); err != nil {
        return
	}
	//fmt.Println(r.Data.Attributes.Uri)
	// cut prefix with strings 
	encoded := strings.TrimPrefix(r.Data.Attributes.Uri, prefix)
	decoded , err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		log.Println("base64 decode error:", err)
		return
	}
	fmt.Println(string(decoded))
	

	// decode base64
	// decode xml 
	// read r 
	// from 0 to r+1 use the exact headers 
}








