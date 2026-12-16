//go:build !desktop

package main

import laravel "go.laravel.com"

func prepare(*laravel.Options) error { return nil }
