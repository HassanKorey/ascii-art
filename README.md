```
              ______                       __  __         ______               __     
             /      \                     /  |/  |       /      \             /  |    
            /$$$$$$  |  _______   _______ $$/ $$/       /$$$$$$  |  ______   _$$ |_   
            $$ |__$$ | /       | /       |/  |/  |      $$ |__$$ | /      \ / $$   |  
            $$    $$ |/$$$$$$$/ /$$$$$$$/ $$ |$$ |      $$    $$ |/$$$$$$  |$$$$$$/   
            $$$$$$$$ |$$      \ $$ |      $$ |$$ |      $$$$$$$$ |$$ |  $$/   $$ | __ 
            $$ |  $$ | $$$$$$  |$$ \_____ $$ |$$ |      $$ |  $$ |$$ |        $$ |/  |
            $$ |  $$ |/     $$/ $$       |$$ |$$ |      $$ |  $$ |$$ |        $$  $$/ 
            $$/   $$/ $$$$$$$/   $$$$$$$/ $$/ $$/       $$/   $$/ $$/          $$$$/  
                                                                          
                                                                          
```
![Go](https://img.shields.io/badge/Go-1.22-blue?logo=go)
![Tests](https://img.shields.io/badge/tests-passing-brightgreen)
![Status](https://img.shields.io/badge/status-completed-brightgreen)
![Project](https://img.shields.io/badge/project-school-blueviolet)

## Table Of Content

- [Description](#description)
- [Installation](#Installation)
- [Instructions & Usage](#instructions--usage)
- [Project Structure](#project-structure)
- [Example](#example)
- [Limitations](#limitations)


## Description:
 Ascii Art is a command line tool written in go that takes in a string as an argument and draws the string passed into it in an artistic style.

## Installation
```sh
git clone https://acad.learn2earn.ng/git/iajibose/ascii-art

cd ascii-art

go build ./...
```

## Instructions & Usage:

To use the programme, you have to pass in two arguments, one of which is a string.
```sh
go run . "Hello World!"
```

## Project Structure 

```
.
├── go.mod
├── main.go
├── main_test.go
├── README.md
├── shadow.txt
├── standard.txt
└── thinkertoy.txt
```

## Example

Input
```
go run . "hello" | cat -e
```

Output
```
 _              _   _          $
| |            | | | |         $
| |__     ___  | | | |   ___   $
|  _ \   / _ \ | | | |  / _ \  $
| | | | |  __/ | | | | | (_) | $
|_| |_|  \___| |_| |_|  \___/  $
                               $
                               $
```

## Limitations

- The programme's output is not responsive.
- Choosing of preferred style is only done programatically


                                                                                        
                                                                                                    
                                                                                                    
                                                                                                    
                                                                                                                