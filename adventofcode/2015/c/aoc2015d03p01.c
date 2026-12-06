#include <stdio.h>
#include <string.h>

int logic(char input[]) {
  int floor = 0;
  int i;

  for (i = 0; i < strlen(input); i++) {
    if (input[i] == '(') {
      floor++;
    }
    if (input[i] == ')') {
      floor--;
    }
  }

  return floor;
}

void main() {
  // FILE *fptr;
  //
  // fptr = fopen("input.txt", "r");
  char input[] = "(())";
  int result = logic(input);

  if (result != 0) {
    printf("expected 0 but got %d\n", result);
  } else {
    printf("Test passed");
  }

  char input2[] = "(()(()(";

  int result2 = logic(input2);
  if (result != 3) {
    printf("expected 3 but got %d\n", result);
  } else {
    printf("Test passed");
  }

  return;
}
