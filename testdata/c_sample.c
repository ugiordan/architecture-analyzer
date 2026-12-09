#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct config {
    int port;
    char *hostname;
    int max_connections;
};

typedef struct {
    int x;
    int y;
} point_t;

static int helper_func(int a, int b) {
    return a + b;
}

int add(int x, int y) {
    int result = helper_func(x, y);
    return result;
}

char *create_message(const char *prefix, int count) {
    char *buf = malloc(256);
    if (buf == NULL) {
        return NULL;
    }
    snprintf(buf, 256, "%s: %d", prefix, count);
    return buf;
}

void process_config(struct config *cfg) {
    printf("port: %d\n", cfg->port);
    printf("host: %s\n", cfg->hostname);
}

int complex_function(int *arr, int len) {
    int sum = 0;
    for (int i = 0; i < len; i++) {
        if (arr[i] > 0 && arr[i] < 100) {
            sum += arr[i];
        } else if (arr[i] >= 100) {
            sum += 100;
        }
    }
    while (sum > 1000) {
        sum /= 2;
    }
    return sum;
}

void test_add(void) {
    int result = add(1, 2);
    printf("result: %d\n", result);
}

int **create_matrix(int rows, int cols) {
    int **matrix = malloc(rows * sizeof(int *));
    return matrix;
}

struct ops {
    int (*read)(int fd, void *buf, int len);
    void (*write)(int fd, const void *buf, int len);
    void (*close)(int fd);
};

void (*signal_handler)(int);

int main(int argc, char *argv[]) {
    struct config cfg = {8080, "localhost", 100};
    process_config(&cfg);

    char *msg = create_message("hello", 42);
    if (msg) {
        printf("%s\n", msg);
        free(msg);
    }

    int nums[] = {1, 2, 3, 4, 5};
    int total = complex_function(nums, 5);
    printf("total: %d\n", total);

    return 0;
}
