package com.example.demo;

import java.util.List;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.RestController;

@RestController
public class ItemController {

    private final List<String> items = List.of(
            "apple",
            "banana",
            "orange"
    );

    @GetMapping("/items")
    public List<String> getItems() {
        return items;
    }
}
