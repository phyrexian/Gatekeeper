# Gatekeeper

Gatekeeper is a small CLI application that: 

* Accepts stdin
* Shows you what it took in
* Asks you if you want to spit that input back out

...And that's it. 

Often;   people will instruct you to install something by "piping curl into bash" -> This is one of the WORST ideas in the world. 

Once installed;  you can use the app like this: 

```
# Installing Homebrew?

# Normally;  the homebrew team would ask you to run 

/bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"

# Instead;  you can run: 

curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh | ./gatekeeper | bash

# This will 
# * fetch the script, 
# * Show it to you
# * If you say yes;   run it
# * if you say no;  exit safely

```

This application is not a substitute for checking scripts before you run them;   it just makes life a little easier. 

# Building and installing

It's a go app;  so as long as you have [Go](https://go.dev/dl/) installed then simply:

```
# Fetch the repo (one time)
git clone https://github.com/phyrexian/Gatekeeper.git && cd Gatekeeper
# Build the application
go build -o gatekeeper main.go
# Install the binary
sudo cp gatekeeper /usr/local/bin/gatekeeper
```

If you make a change to main.go;  simply re-run the build and install commands above to update. 

# Contributing

Go wild!

There's a million things an app like this could use; do with it what works for you and your environment.
