#ifndef C_HEADER_H
#define C_HEADER_H

struct buffer {
    char *data;
    int size;
    int capacity;
};

int add(int x, int y);
char *create_message(const char *prefix, int count);
void process_config(struct config *cfg);
int complex_function(int *arr, int len);
int **create_matrix(int rows, int cols);

#endif
